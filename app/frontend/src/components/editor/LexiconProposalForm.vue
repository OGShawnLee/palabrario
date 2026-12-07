<script setup lang="ts">
import { computed, reactive, ref } from "vue"
import { api } from "@/api"
import ProposalStepDefinition from "@/components/editor/ProposalStepDefinition.vue"
import ProposalStepMediaConcepts from "@/components/editor/ProposalStepMediaConcepts.vue"
import ProposalStepWordRegion from "@/components/editor/ProposalStepWordRegion.vue"
import { useAuth } from "@/composables/useAuth"
import {
  AccountRole,
  WordGender,
  type CreateExampleInput,
  type WordSearchResult,
} from "@bindings/palabrario/pkg/models/index.js"

const { currentUser } = useAuth()
const isAdmin = computed(() => currentUser.value?.role === AccountRole.RoleAdmin)

const emit = defineEmits<{
  submitted: [message: string]
}>()

type ProposalMode = "new-word" | "add-sense"
type WizardStep = 1 | 2 | 3

const currentStep = ref<WizardStep>(1)
const mode = ref<ProposalMode>("new-word")
const selectedWord = ref<WordSearchResult | null>(null)

const wordForm = reactive({
  lemma: "",
  part_of_speech: "sustantivo",
  gender: WordGender.GenderNeutral,
  etymology: "",
  friendly_blurb: "",
  origin_region_code: "",
  image_url: "",
})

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

const examples = ref<Array<{ sentence: string; source: string }>>([])
const selectedConceptIds = ref<number[]>([])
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

function resetForm() {
  currentStep.value = 1
  mode.value = "new-word"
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
    const notice = formatSubmissionNotice(submittedLemma, submitForReview, isAdmin.value)
    emit("submitted", notice)
  } catch (err) {
    submitError.value =
      err instanceof Error && err.message ? err.message : "Unable to submit proposal."
  } finally {
    isSubmitting.value = false
  }
}
function formatSubmissionNotice(lemma: string, submitForReview: boolean, admin: boolean): string {
  if (!submitForReview) return `Draft for "${lemma}" saved privately.`
  if (admin) return `Entry for "${lemma}" published directly.`
  return `Proposal for "${lemma}" submitted for quorum review.`
}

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
      <ProposalStepWordRegion
        v-if="currentStep === 1"
        v-model:mode="mode"
        v-model:selected-word="selectedWord"
        v-model:lemma="wordForm.lemma"
        v-model:part-of-speech="wordForm.part_of_speech"
        v-model:gender="wordForm.gender"
        v-model:origin-region-code="wordForm.origin_region_code"
        v-model:etymology="wordForm.etymology"
        v-model:friendly-blurb="wordForm.friendly_blurb"
        v-model:region-code="senseForm.region_code"
        :is-step1-valid="isStep1Valid"
        @next="goToStep(2)"
      />

      <ProposalStepDefinition
        v-else-if="currentStep === 2"
        v-model:short-definition="senseForm.short_definition"
        v-model:definition="senseForm.definition"
        v-model:cefr-level="senseForm.cefr_level"
        v-model:usage-frequency="senseForm.usage_frequency"
        v-model:is-primary="senseForm.is_primary"
        v-model:is-taboo-or-vulgar="senseForm.is_taboo_or_vulgar"
        v-model:cultural-note="senseForm.cultural_note"
        :is-step2-valid="isStep2Valid"
        @back="goToStep(1)"
        @next="goToStep(3)"
      />

      <ProposalStepMediaConcepts
        v-else
        v-model:examples="examples"
        v-model:word-image-url="wordForm.image_url"
        v-model:sense-image-url="senseForm.image_url"
        v-model:selected-concept-ids="selectedConceptIds"
        :mode="mode"
        :is-submitting="isSubmitting"
        :is-admin="isAdmin"
        :submit-error="submitError"
        @back="goToStep(2)"
        @save-draft="submitProposal(false)"
      />
    </form>
  </div>
</template>
