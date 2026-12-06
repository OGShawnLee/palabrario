<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue"
import { Plus, Search, Trash2, Upload } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import ImageCropDialog from "@/components/ui/ImageCropDialog.vue"
import { useAuth } from "@/composables/useAuth"
import { REGIONS } from "@/data/regions"
import {
  AccountRole,
  WordGender,
  type CreateExampleInput,
  type SemanticConcept,
  type WordSearchResult,
} from "@bindings/palabrario/pkg/models/index.js"

const { currentUser } = useAuth()
const isAdmin = computed(() => currentUser.value?.role === AccountRole.RoleAdmin)

const emit = defineEmits<{
  submitted: [message: string]
}>()

type ProposalMode = "new-word" | "add-sense"
type WizardStep = 1 | 2 | 3

const POS_OPTIONS = [
  { value: "sustantivo", label: "Noun" },
  { value: "verbo", label: "Verb" },
  { value: "adjetivo", label: "Adjective" },
  { value: "adverbio", label: "Adverb" },
  { value: "modismo", label: "Idiom" },
  { value: "interjección", label: "Interjection" },
]

const GENDER_OPTIONS: Array<{ value: WordGender; label: string }> = [
  { value: WordGender.GenderNeutral, label: "Neutral" },
  { value: WordGender.GenderMale, label: "Masculine" },
  { value: WordGender.GenderFemale, label: "Feminine" },
  { value: WordGender.GenderAmbiguous, label: "Ambiguous" },
]

const CEFR_OPTIONS = [
  { value: "A1", label: "A1" },
  { value: "A2", label: "A2" },
  { value: "B1", label: "B1" },
  { value: "B2", label: "B2" },
  { value: "C1", label: "C1" },
  { value: "C2", label: "C2" },
  { value: "NATIVO", label: "Native" },
]

const FREQUENCY_OPTIONS = [
  { value: "EVERYDAY", label: "Everyday" },
  { value: "COMMON", label: "Common" },
  { value: "RARE", label: "Rare" },
  { value: "SLANG", label: "Slang" },
  { value: "ARCHAIC", label: "Archaic" },
]

const currentStep = ref<WizardStep>(1)
const mode = ref<ProposalMode>("new-word")
const showWordDetails = ref(false)

// Existing word search state (for add-sense mode)
const wordQuery = ref("")
const wordResults = ref<WordSearchResult[]>([])
const isSearchingWords = ref(false)
const wordSearchError = ref<string | null>(null)
const selectedWord = ref<WordSearchResult | null>(null)

// Word fields
const wordForm = reactive({
  lemma: "",
  part_of_speech: "sustantivo",
  gender: WordGender.GenderNeutral,
  etymology: "",
  friendly_blurb: "",
  origin_region_code: "",
  image_url: "",
})

// Sense fields
const senseForm = reactive({
  region_code: "MX",
  short_definition: "",
  definition: "",
  cefr_level: "B1",
  usage_frequency: "COMMON",
  is_primary: true,
  is_taboo_or_vulgar: false,
  cultural_note: "",
  image_url: "",
})

// Examples
const examples = ref<Array<{ sentence: string; source: string }>>([])

// Media upload states
const isUploadingWordImage = ref(false)
const isUploadingSenseImage = ref(false)
const mediaError = ref<string | null>(null)

// Semantic concepts (heteronyms)
const concepts = ref<SemanticConcept[]>([])
const conceptSearch = ref("")
const isLoadingConcepts = ref(false)
const selectedConceptIds = ref<number[]>([])
const showNewConceptForm = ref(false)
const newConceptKey = ref("")
const newConceptDescription = ref("")
const isCreatingConcept = ref(false)
const conceptError = ref<string | null>(null)

// Submit state
const isSubmitting = ref(false)
const submitError = ref<string | null>(null)

const isStep1Valid = computed(() => {
  if (!senseForm.region_code) return false
  if (mode.value === "add-sense") {
    return selectedWord.value !== null
  }
  return wordForm.lemma.trim().length > 0 && wordForm.part_of_speech.trim().length > 0
})

const isStep2Valid = computed(() => {
  return (
    senseForm.short_definition.trim().length > 0 &&
    senseForm.short_definition.trim().length <= 255 &&
    senseForm.definition.trim().length > 0
  )
})

function goToStep(step: WizardStep) {
  submitError.value = null
  currentStep.value = step
}

async function searchExistingWords() {
  const q = wordQuery.value.trim()
  if (!q) {
    wordResults.value = []
    return
  }
  isSearchingWords.value = true
  wordSearchError.value = null
  try {
    wordResults.value = await api.dictionary.searchWords(q, "", 10)
  } catch (err) {
    wordSearchError.value =
      err instanceof Error && err.message ? err.message : "Unable to search dictionary."
  } finally {
    isSearchingWords.value = false
  }
}

function addExample() {
  examples.value.push({ sentence: "", source: "" })
}

function removeExample(index: number) {
  examples.value.splice(index, 1)
}

const MAX_IMAGE_BYTES = 5 * 1024 * 1024
const cropDialogOpen = ref(false)
const pendingCropFile = ref<File | null>(null)
const pendingCropCategory = ref<"word" | "sense">("sense")

function handleImageUpload(category: "word" | "sense", event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  mediaError.value = null
  if (file.size === 0) {
    mediaError.value = "Selected image is empty."
    input.value = ""
    return
  }
  if (file.size > MAX_IMAGE_BYTES) {
    mediaError.value = "Image must be 5 MB or smaller."
    input.value = ""
    return
  }

  pendingCropCategory.value = category
  pendingCropFile.value = file
  cropDialogOpen.value = true
  input.value = ""
}

async function handleImageCropped(payload: { filename: string; bytes: number[] }) {
  const category = pendingCropCategory.value
  if (category === "word") {
    isUploadingWordImage.value = true
  } else {
    isUploadingSenseImage.value = true
  }
  mediaError.value = null

  try {
    const uploaded = await api.media.uploadImage(category, payload.filename, payload.bytes)
    if (category === "word") {
      wordForm.image_url = uploaded.url
    } else {
      senseForm.image_url = uploaded.url
    }
  } catch (err) {
    mediaError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload image."
  } finally {
    if (category === "word") {
      isUploadingWordImage.value = false
    } else {
      isUploadingSenseImage.value = false
    }
    pendingCropFile.value = null
  }
}

async function loadConcepts() {
  isLoadingConcepts.value = true
  conceptError.value = null
  try {
    concepts.value = await api.dictionary.listConcepts(conceptSearch.value.trim())
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to load concepts."
  } finally {
    isLoadingConcepts.value = false
  }
}

function toggleConcept(conceptId: number) {
  const idx = selectedConceptIds.value.indexOf(conceptId)
  if (idx >= 0) {
    selectedConceptIds.value.splice(idx, 1)
  } else {
    selectedConceptIds.value.push(conceptId)
  }
}

async function createConcept() {
  const key = newConceptKey.value.trim()
  const desc = newConceptDescription.value.trim()
  if (!key || !desc || isCreatingConcept.value) return

  conceptError.value = null
  isCreatingConcept.value = true
  try {
    const created = await api.dictionary.createConcept({
      concept_key: key,
      universal_description: desc,
    })
    concepts.value.unshift(created)
    if (!selectedConceptIds.value.includes(created.id_concept)) {
      selectedConceptIds.value.push(created.id_concept)
    }
    newConceptKey.value = ""
    newConceptDescription.value = ""
    showNewConceptForm.value = false
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to create semantic concept."
  } finally {
    isCreatingConcept.value = false
  }
}

function resetForm() {
  currentStep.value = 1
  mode.value = "new-word"
  showWordDetails.value = false
  wordQuery.value = ""
  wordResults.value = []
  selectedWord.value = null
  wordForm.lemma = ""
  wordForm.part_of_speech = "sustantivo"
  wordForm.gender = WordGender.GenderNeutral
  wordForm.etymology = ""
  wordForm.friendly_blurb = ""
  wordForm.origin_region_code = ""
  wordForm.image_url = ""
  senseForm.region_code = "MX"
  senseForm.short_definition = ""
  senseForm.definition = ""
  senseForm.cefr_level = "B1"
  senseForm.usage_frequency = "COMMON"
  senseForm.is_primary = true
  senseForm.is_taboo_or_vulgar = false
  senseForm.cultural_note = ""
  senseForm.image_url = ""
  examples.value = []
  selectedConceptIds.value = []
  submitError.value = null
}

async function submitProposal(submitForReview = true) {
  if (!isStep1Valid.value || !isStep2Valid.value || isSubmitting.value) return

  submitError.value = null
  isSubmitting.value = true

  const validExamples: CreateExampleInput[] = examples.value
    .map((ex) => ({
      sentence: ex.sentence.trim(),
      source: ex.source.trim() || null,
    }))
    .filter((ex) => ex.sentence.length >= 5)

  const sensePayload = {
    region_code: senseForm.region_code,
    short_definition: senseForm.short_definition.trim(),
    definition: senseForm.definition.trim(),
    is_primary: senseForm.is_primary,
    is_taboo_or_vulgar: senseForm.is_taboo_or_vulgar,
    cultural_note: senseForm.cultural_note.trim() || null,
    image_url: senseForm.image_url || null,
    cefr_level: senseForm.cefr_level,
    usage_frequency: senseForm.usage_frequency,
    concept_ids: selectedConceptIds.value.length > 0 ? [...selectedConceptIds.value] : undefined,
    examples: validExamples.length > 0 ? validExamples : undefined,
    submit_for_review: submitForReview,
  }

  try {
    let submittedLemma = ""
    if (mode.value === "add-sense" && selectedWord.value) {
      submittedLemma = selectedWord.value.lemma
      await api.dictionary.createSense(selectedWord.value.id_word, sensePayload)
    } else {
      submittedLemma = wordForm.lemma.trim()
      await api.dictionary.createWord({
        lemma: submittedLemma,
        part_of_speech: wordForm.part_of_speech.trim(),
        gender: wordForm.gender,
        etymology: wordForm.etymology.trim() || null,
        friendly_blurb: wordForm.friendly_blurb.trim() || null,
        image_url: wordForm.image_url || null,
        origin_region_code: wordForm.origin_region_code || null,
        initial_sense: sensePayload,
      })
    }
    resetForm()
    const notice = !submitForReview
      ? `Draft for "${submittedLemma}" saved privately.`
      : isAdmin.value
        ? `Entry for "${submittedLemma}" published directly.`
        : `Proposal for "${submittedLemma}" submitted for quorum review.`
    emit("submitted", notice)
  } catch (err) {
    submitError.value =
      err instanceof Error && err.message ? err.message : "Unable to submit proposal."
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  void loadConcepts()
})
</script>

<template>
  <div class="border border-light bg-white p-6 sm:p-8 flex flex-col gap-8 rounded-none">
    <ol class="flex flex-wrap gap-6 text-sm border-b border-light pb-4">
      <li :class="currentStep === 1 ? 'text-main font-bold' : 'text-dull'">
        01 / Word &amp; Region
      </li>
      <li :class="currentStep === 2 ? 'text-main font-bold' : 'text-dull'">
        02 / Definition &amp; Register
      </li>
      <li :class="currentStep === 3 ? 'text-main font-bold' : 'text-dull'">
        03 / Examples, Media &amp; Concepts
      </li>
    </ol>

    <form class="flex flex-col gap-6" @submit.prevent="submitProposal(true)">
      <!-- Step 1: Word & Region -->
      <template v-if="currentStep === 1">
        <div class="flex flex-col gap-2">
          <p class="section-label !mb-0">Proposal type</p>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
            <button
              type="button"
              :class="mode === 'new-word' ? 'button-main' : 'button-side'"
              :aria-pressed="mode === 'new-word'"
              @click="mode = 'new-word'"
            >
              New Word + Initial Sense
            </button>
            <button
              type="button"
              :class="mode === 'add-sense' ? 'button-main' : 'button-side'"
              :aria-pressed="mode === 'add-sense'"
              @click="mode = 'add-sense'"
            >
              Add Sense to Existing Word
            </button>
          </div>
        </div>

        <template v-if="mode === 'add-sense'">
          <div class="flex flex-col gap-3 border border-light bg-ground p-4">
            <FormField id="existing-word-search" label="Find existing word">
              <div class="flex gap-2">
                <input
                  id="existing-word-search"
                  v-model="wordQuery"
                  type="text"
                  placeholder="Search by Spanish lemma..."
                  class="field flex-1 bg-white"
                  @keydown.enter.prevent="searchExistingWords"
                />
                <button
                  type="button"
                  class="button-side inline-flex items-center gap-2"
                  :disabled="isSearchingWords"
                  @click="searchExistingWords"
                >
                  <Search class="size-4" />
                  <span>{{ isSearchingWords ? "Searching..." : "Search" }}</span>
                </button>
              </div>
            </FormField>

            <div
              v-if="wordSearchError"
              role="alert"
              class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
            >
              {{ wordSearchError }}
            </div>

            <div
              v-if="selectedWord"
              class="border border-main bg-white p-3 flex items-center justify-between gap-3"
            >
              <div class="flex flex-col">
                <span class="text-sm font-bold text-main">
                  {{ selectedWord.lemma }} · {{ selectedWord.part_of_speech }}
                </span>
                <span class="text-xs text-side">{{ selectedWord.short_definition }}</span>
              </div>
              <button
                type="button"
                class="button-side button--small"
                @click="selectedWord = null"
              >
                Change
              </button>
            </div>

            <ul
              v-else-if="wordResults.length > 0"
              class="border border-light divide-y divide-light bg-white"
            >
              <li
                v-for="item in wordResults"
                :key="item.id_word"
                class="p-3 flex items-center justify-between gap-3"
              >
                <div class="flex flex-col">
                  <span class="text-sm font-bold text-main">
                    {{ item.lemma }}
                    <span class="font-normal text-dull">({{ item.part_of_speech }})</span>
                  </span>
                  <span class="text-xs text-side">{{ item.short_definition }}</span>
                </div>
                <button
                  type="button"
                  class="button-side button--small"
                  @click="selectedWord = item"
                >
                  Select
                </button>
              </li>
            </ul>
          </div>
        </template>

        <template v-else>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <FormField id="word-lemma" label="Lemma">
              <input
                id="word-lemma"
                v-model="wordForm.lemma"
                type="text"
                required
                placeholder="e.g. chamba"
                class="field w-full"
              />
            </FormField>

            <FormField id="word-pos" label="Part of speech">
              <select
                id="word-pos"
                v-model="wordForm.part_of_speech"
                class="field w-full bg-white"
              >
                <option v-for="pos in POS_OPTIONS" :key="pos.value" :value="pos.value">
                  {{ pos.label }}
                </option>
              </select>
            </FormField>

            <FormField id="word-gender" label="Grammatical gender">
              <select
                id="word-gender"
                v-model="wordForm.gender"
                class="field w-full bg-white"
              >
                <option
                  v-for="gender in GENDER_OPTIONS"
                  :key="gender.value"
                  :value="gender.value"
                >
                  {{ gender.label }}
                </option>
              </select>
            </FormField>
          </div>

          <div class="flex flex-col gap-3">
            <button
              type="button"
              class="text-xs font-bold text-main underline self-start bg-transparent"
              @click="showWordDetails = !showWordDetails"
            >
              {{ showWordDetails ? "Hide optional etymology & origin" : "+ Add etymology, cultural blurb & origin region" }}
            </button>

            <div
              v-if="showWordDetails"
              class="border border-light bg-ground p-4 flex flex-col gap-4"
            >
              <FormField id="word-origin-region" label="Endemic origin region (optional)">
                <select
                  id="word-origin-region"
                  v-model="wordForm.origin_region_code"
                  class="field w-full bg-white"
                >
                  <option value="">General / unspecified</option>
                  <option v-for="region in REGIONS" :key="region.code" :value="region.code">
                    {{ region.name }}
                  </option>
                </select>
              </FormField>

              <FormField id="word-etymology" label="Etymology (optional)">
                <textarea
                  id="word-etymology"
                  v-model="wordForm.etymology"
                  rows="2"
                  placeholder="Historical or indigenous linguistic root..."
                  class="field !h-auto min-h-20 py-3 w-full resize-none bg-white auto-grow-textarea"
                />
              </FormField>

              <FormField id="word-friendly-blurb" label="Editorial blurb (optional)">
                <textarea
                  id="word-friendly-blurb"
                  v-model="wordForm.friendly_blurb"
                  rows="2"
                  placeholder="Engaging narrative explaining the soul of the word..."
                  class="field !h-auto min-h-20 py-3 w-full resize-none bg-white auto-grow-textarea"
                />
              </FormField>
            </div>
          </div>
        </template>

        <div class="flex flex-col gap-2">
          <p class="section-label !mb-0">Sense dialect region</p>
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
            <button
              v-for="region in REGIONS"
              :key="region.code"
              type="button"
              class="button--small"
              :class="senseForm.region_code === region.code ? 'button-main' : 'button-side'"
              :aria-pressed="senseForm.region_code === region.code"
              @click="senseForm.region_code = region.code"
            >
              {{ region.name }}
            </button>
          </div>
        </div>

        <div class="flex justify-end pt-2 border-t border-light">
          <button
            type="button"
            class="button-main"
            :disabled="!isStep1Valid"
            @click="goToStep(2)"
          >
            Continue to Definition
          </button>
        </div>
      </template>

      <!-- Step 2: Definition & Register -->
      <template v-else-if="currentStep === 2">
        <FormField
          id="sense-short-definition"
          label="Short definition"
          hint="Concise gloss (up to 255 characters) for search results and trivia."
        >
          <input
            id="sense-short-definition"
            v-model="senseForm.short_definition"
            type="text"
            required
            maxlength="255"
            placeholder="e.g. Trabajo, empleo u ocupación"
            class="field w-full"
          />
        </FormField>

        <FormField id="sense-definition" label="Full lexicographical definition">
          <textarea
            id="sense-definition"
            v-model="senseForm.definition"
            rows="3"
            required
            placeholder="Formal, clear definition in Spanish..."
            class="field !h-auto min-h-24 py-3 w-full resize-none auto-grow-textarea"
          />
        </FormField>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div class="flex flex-col gap-2">
            <p class="section-label !mb-0">CEFR level</p>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="level in CEFR_OPTIONS"
                :key="level.value"
                type="button"
                class="button--small"
                :class="senseForm.cefr_level === level.value ? 'button-main' : 'button-side'"
                :aria-pressed="senseForm.cefr_level === level.value"
                @click="senseForm.cefr_level = level.value"
              >
                {{ level.label }}
              </button>
            </div>
          </div>

          <div class="flex flex-col gap-2">
            <p class="section-label !mb-0">Usage frequency</p>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="freq in FREQUENCY_OPTIONS"
                :key="freq.value"
                type="button"
                class="button--small"
                :class="senseForm.usage_frequency === freq.value ? 'button-main' : 'button-side'"
                :aria-pressed="senseForm.usage_frequency === freq.value"
                @click="senseForm.usage_frequency = freq.value"
              >
                {{ freq.label }}
              </button>
            </div>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 border border-light bg-ground p-4">
          <label class="flex items-center gap-3 text-sm font-medium text-main cursor-pointer">
            <input v-model="senseForm.is_primary" type="checkbox" class="size-4 accent-black" />
            <span>Primary sense for this word</span>
          </label>
          <label class="flex items-center gap-3 text-sm font-medium text-main cursor-pointer">
            <input
              v-model="senseForm.is_taboo_or_vulgar"
              type="checkbox"
              class="size-4 accent-black"
            />
            <span>Taboo or vulgar register</span>
          </label>
        </div>

        <FormField
          id="sense-cultural-note"
          label="Cultural note (optional)"
          hint="Pragmatic nuance or false-friend warning across regions."
        >
          <textarea
            id="sense-cultural-note"
            v-model="senseForm.cultural_note"
            rows="2"
            placeholder="Usage notes across regions..."
            class="field !h-auto min-h-20 py-3 w-full resize-none auto-grow-textarea"
          />
        </FormField>

        <div class="flex items-center justify-between pt-2 border-t border-light">
          <button type="button" class="button-side" @click="goToStep(1)">Back</button>
          <button
            type="button"
            class="button-main"
            :disabled="!isStep2Valid"
            @click="goToStep(3)"
          >
            Continue to Examples &amp; Media
          </button>
        </div>
      </template>

      <!-- Step 3: Examples, Media & Heteronym Concepts -->
      <template v-else>
        <section class="flex flex-col gap-3">
          <div class="flex items-center justify-between gap-2">
            <div>
              <h4 class="section-label !mb-0">Contextual examples</h4>
              <p class="text-xs text-dull">Add real-world Spanish sentences (min. 5 characters).</p>
            </div>
            <button
              type="button"
              class="button-side button--small inline-flex items-center gap-1.5"
              @click="addExample"
            >
              <Plus class="size-4" />
              <span>Add example</span>
            </button>
          </div>

          <div
            v-if="examples.length === 0"
            class="border border-light bg-ground p-3 text-sm text-dull"
          >
            No examples added yet. You can still submit or add one above.
          </div>

          <div v-else class="flex flex-col gap-3">
            <div
              v-for="(example, index) in examples"
              :key="index"
              class="border border-light bg-ground p-4 flex flex-col gap-3"
            >
              <div class="flex items-center justify-between">
                <span class="text-xs font-bold text-dull">Example {{ index + 1 }}</span>
                <button
                  type="button"
                  class="text-xs font-bold text-main underline inline-flex items-center gap-1 bg-transparent"
                  @click="removeExample(index)"
                >
                  <Trash2 class="size-3.5" />
                  <span>Remove</span>
                </button>
              </div>
              <FormField :id="`example-sentence-${index}`" label="Sentence">
                <textarea
                  :id="`example-sentence-${index}`"
                  v-model="example.sentence"
                  rows="2"
                  placeholder="Por fin conseguí una chamba estable cerca de mi casa."
                  class="field !h-auto min-h-20 py-3 w-full resize-none bg-white auto-grow-textarea"
                />
              </FormField>
              <FormField :id="`example-source-${index}`" label="Source (optional)">
                <input
                  :id="`example-source-${index}`"
                  v-model="example.source"
                  type="text"
                  placeholder="e.g. Habla cotidiana · México"
                  class="field w-full bg-white"
                />
              </FormField>
            </div>
          </div>
        </section>

        <section class="flex flex-col gap-3 border-t border-light pt-5">
          <div>
            <h4 class="section-label !mb-0">Media attachments</h4>
            <p class="text-xs text-dull">Optional reference images (max 5 MB).</p>
          </div>

          <div
            v-if="mediaError"
            role="alert"
            class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
          >
            {{ mediaError }}
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div
              v-if="mode === 'new-word'"
              class="border border-light bg-ground p-4 flex flex-col gap-3"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-sm font-bold text-main">Word image</span>
                <button
                  v-if="wordForm.image_url"
                  type="button"
                  class="text-xs font-bold text-main underline bg-transparent"
                  @click="wordForm.image_url = ''"
                >
                  Remove
                </button>
              </div>
              <img
                v-if="wordForm.image_url"
                :src="wordForm.image_url"
                alt="Word preview"
                class="w-full max-w-xs aspect-video border border-light object-cover"
              />
              <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer w-fit">
                <Upload class="size-4" />
                <span>{{ isUploadingWordImage ? "Uploading..." : "Upload word image" }}</span>
                <input
                  type="file"
                  accept="image/*"
                  class="sr-only"
                  :disabled="isUploadingWordImage"
                  @change="handleImageUpload('word', $event)"
                />
              </label>
            </div>

            <div class="border border-light bg-ground p-4 flex flex-col gap-3">
              <div class="flex items-center justify-between gap-2">
                <span class="text-sm font-bold text-main">Sense image</span>
                <button
                  v-if="senseForm.image_url"
                  type="button"
                  class="text-xs font-bold text-main underline bg-transparent"
                  @click="senseForm.image_url = ''"
                >
                  Remove
                </button>
              </div>
              <img
                v-if="senseForm.image_url"
                :src="senseForm.image_url"
                alt="Sense preview"
                class="w-full max-w-xs aspect-video border border-light object-cover"
              />
              <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer w-fit">
                <Upload class="size-4" />
                <span>{{ isUploadingSenseImage ? "Uploading..." : "Upload sense image" }}</span>
                <input
                  type="file"
                  accept="image/*"
                  class="sr-only"
                  :disabled="isUploadingSenseImage"
                  @change="handleImageUpload('sense', $event)"
                />
              </label>
            </div>
          </div>
        </section>

        <section class="flex flex-col gap-3 border-t border-light pt-5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h4 class="section-label !mb-0">Heteronym concepts</h4>
              <p class="text-xs text-dull">
                Link this sense to a universal semantic concept to connect regional equivalents.
              </p>
            </div>
            <button
              type="button"
              class="button-side button--small"
              @click="showNewConceptForm = !showNewConceptForm"
            >
              {{ showNewConceptForm ? "Cancel new concept" : "+ New concept" }}
            </button>
          </div>

          <div
            v-if="conceptError"
            role="alert"
            class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
          >
            {{ conceptError }}
          </div>

          <div
            v-if="showNewConceptForm"
            class="border border-light bg-ground p-4 flex flex-col gap-3"
          >
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <FormField id="new-concept-key" label="Concept key">
                <input
                  id="new-concept-key"
                  v-model="newConceptKey"
                  type="text"
                  placeholder="e.g. street_market"
                  class="field w-full bg-white"
                />
              </FormField>
              <FormField id="new-concept-desc" label="Universal description">
                <input
                  id="new-concept-desc"
                  v-model="newConceptDescription"
                  type="text"
                  placeholder="e.g. Mercado ambulante tradicional al aire libre"
                  class="field w-full bg-white"
                />
              </FormField>
            </div>
            <button
              type="button"
              class="button-main button--small w-fit"
              :disabled="!newConceptKey.trim() || !newConceptDescription.trim() || isCreatingConcept"
              @click="createConcept"
            >
              {{ isCreatingConcept ? "Creating..." : "Create & Link Concept" }}
            </button>
          </div>

          <div class="flex gap-2">
            <input
              v-model="conceptSearch"
              type="text"
              placeholder="Filter semantic concepts..."
              class="field flex-1"
              @keydown.enter.prevent="loadConcepts"
            />
            <button
              type="button"
              class="button-side"
              :disabled="isLoadingConcepts"
              @click="loadConcepts"
            >
              Filter
            </button>
          </div>

          <div v-if="concepts.length > 0" class="flex flex-wrap gap-2">
            <button
              v-for="concept in concepts"
              :key="concept.id_concept"
              type="button"
              class="button--small text-left"
              :class="selectedConceptIds.includes(concept.id_concept) ? 'button-main' : 'button-side'"
              :aria-pressed="selectedConceptIds.includes(concept.id_concept)"
              @click="toggleConcept(concept.id_concept)"
            >
              {{ concept.concept_key }} · {{ concept.universal_description }}
            </button>
          </div>
          <p v-else class="text-xs text-dull">No semantic concepts found.</p>
        </section>

        <div
          v-if="submitError"
          role="alert"
          class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
        >
          {{ submitError }}
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 pt-4 border-t border-light">
          <button
            type="button"
            class="button-side"
            :disabled="isSubmitting"
            @click="goToStep(2)"
          >
            Back
          </button>
          <div class="flex flex-wrap items-center gap-3">
            <button
              type="button"
              class="button-side"
              :disabled="isSubmitting"
              @click="submitProposal(false)"
            >
              Save as Draft
            </button>
            <button
              type="submit"
              class="button-main"
              :disabled="isSubmitting"
            >
              {{
                isSubmitting
                  ? "Submitting..."
                  : isAdmin
                    ? "Publish Entry"
                    : "Submit Proposal"
              }}
            </button>
          </div>
        </div>
      </template>
    </form>

    <ImageCropDialog
      v-model:open="cropDialogOpen"
      :file="pendingCropFile"
      @cropped="handleImageCropped"
    />
  </div>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
