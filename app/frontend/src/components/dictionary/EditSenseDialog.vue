<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Search, Upload } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import AppDialog from "@/components/ui/AppDialog.vue"
import ImageCropDialog from "@/components/ui/ImageCropDialog.vue"
import { useAuth } from "@/composables/useAuth"
import {
  AccountRole,
  type CreateSenseRequest,
  type Example,
  type Region,
  type SemanticConcept,
  type SenseDetail,
  type SenseQuorumDetail,
  type UpdateSenseRequest,
} from "@bindings/palabrario/pkg/models/index.js"

const CEFR_OPTIONS = ["A1", "A2", "B1", "B2", "C1", "C2", "NATIVO"] as const

const FREQUENCY_OPTIONS: Array<{ value: string; label: string }> = [
  { value: "EVERYDAY", label: "Everyday" },
  { value: "COMMON", label: "Common" },
  { value: "SLANG", label: "Slang" },
  { value: "RARE", label: "Rare" },
  { value: "ARCHAIC", label: "Archaic" },
]

interface EditableExampleRow {
  id_example: number
  sentence: string
  source: string
  isBusy: boolean
}

const open = defineModel<boolean>("open", { default: false })

const props = withDefaults(
  defineProps<{
    wordId: number
    mode: "edit" | "create"
    sense?: SenseDetail | null
    proposal?: SenseQuorumDetail | null
    totalSenses?: number
    allowDelete?: boolean
  }>(),
  {
    sense: null,
    proposal: null,
    totalSenses: 1,
    allowDelete: true,
  },
)

const emit = defineEmits<{
  saved: []
}>()

const { currentUser } = useAuth()
const isAdmin = computed(() => currentUser.value?.role === AccountRole.RoleAdmin)

const effectiveSense = computed<{
  id_sense: number
  region_code: string
  short_definition: string
  definition: string
  cultural_note: string | null
  image_url: string | null
  cefr_level: string
  usage_frequency: string
  is_primary: boolean
  is_taboo_or_vulgar: boolean
  examples: Example[]
  concept_ids: number[]
} | null>(() => {
  if (props.sense) {
    return {
      id_sense: props.sense.id_sense,
      region_code: props.sense.region_code ?? "",
      short_definition: props.sense.short_definition ?? "",
      definition: props.sense.definition ?? "",
      cultural_note: props.sense.cultural_note ?? null,
      image_url: props.sense.image_url ?? null,
      cefr_level: props.sense.cefr_level || "B1",
      usage_frequency: props.sense.usage_frequency || "COMMON",
      is_primary: Boolean(props.sense.is_primary),
      is_taboo_or_vulgar: Boolean(props.sense.is_taboo_or_vulgar),
      examples: props.sense.examples ?? [],
      concept_ids: props.sense.concept_ids ?? [],
    }
  }
  if (props.proposal) {
    const p = props.proposal.proposal
    return {
      id_sense: p.id_sense,
      region_code: p.region_code ?? "",
      short_definition: p.short_definition ?? "",
      definition: p.definition ?? "",
      cultural_note: p.cultural_note ?? null,
      image_url: p.image_url ?? null,
      cefr_level: p.cefr_level || "B1",
      usage_frequency: p.usage_frequency || "COMMON",
      is_primary: false,
      is_taboo_or_vulgar: Boolean(p.is_taboo_or_vulgar),
      examples: props.proposal.examples ?? [],
      concept_ids: p.concept_ids ?? [],
    }
  }
  return null
})

type SenseTab = "details" | "examples" | "media"

const SENSE_TABS: Array<{ id: SenseTab; num: string; label: string }> = [
  { id: "details", num: "01", label: "Details" },
  { id: "examples", num: "02", label: "Examples" },
  { id: "media", num: "03", label: "Media & Concepts" },
]

const activeTab = ref<SenseTab>("details")
const regionCode = ref("")
const shortDefinition = ref("")
const definition = ref("")
const culturalNote = ref("")
const cefrLevel = ref("B1")
const usageFrequency = ref("COMMON")
type SenseEditorOperation =
  | "idle"
  | "saving"
  | "uploading-image"
  | "mutating-example"
  | "mutating-concept"
  | "creating-concept"
  | "confirming-delete"
  | "deleting"

const operation = ref<SenseEditorOperation>("idle")
const isBusy = computed(
  () => operation.value !== "idle" && operation.value !== "confirming-delete",
)
const isSaving = computed(() => operation.value === "saving")
const isUploadingImage = computed(() => operation.value === "uploading-image")
const isAddingExample = computed(() => operation.value === "mutating-example")
const isMutatingConcept = computed(() => operation.value === "mutating-concept")
const isCreatingConcept = computed(() => operation.value === "creating-concept")
const confirmDeleteOpen = computed({
  get: () => operation.value === "confirming-delete" || operation.value === "deleting",
  set: (val: boolean) => {
    if (operation.value === "deleting") return
    operation.value = val ? "confirming-delete" : "idle"
  },
})
const isDeletingSense = computed(() => operation.value === "deleting")

const isPrimary = ref(false)
const isTabooOrVulgar = ref(false)
const imageUrl = ref("")
const imageRemoved = ref(false)
const mediaError = ref<string | null>(null)
const cropDialogOpen = ref(false)
const pendingCropFile = ref<File | null>(null)
const MAX_IMAGE_BYTES = 5 * 1024 * 1024

// Semantic concepts (heteronyms) state
const concepts = ref<SemanticConcept[]>([])
const conceptSearch = ref("")
const selectedConceptIds = ref<number[]>([])
const isLoadingConcepts = ref(false)
const conceptError = ref<string | null>(null)
const showNewConceptForm = ref(false)
const newConceptKey = ref("")
const newConceptDesc = ref("")

// Initial example fields (create mode)
const initialExampleSentence = ref("")
const initialExampleSource = ref("")

// Inline examples state (edit mode)
const localExamples = ref<EditableExampleRow[]>([])
const newExampleSentence = ref("")
const newExampleSource = ref("")
const exampleError = ref<string | null>(null)

// Delete sense state (edit mode)
const deleteError = ref<string | null>(null)

const regions = ref<Region[]>([])
const isLoadingRegions = ref(false)
const submitError = ref<string | null>(null)

const dialogTitle = computed(() =>
  props.mode === "create" ? "Add Sense" : "Edit Sense",
)
const dialogDescription = computed(() =>
  props.mode === "create"
    ? "Add a regional meaning, CEFR level, and optional usage example to this entry."
    : "Update this regional sense, manage its examples, or remove it from the entry.",
)
const canDeleteSense = computed(
  () => props.allowDelete && (props.totalSenses ?? 1) > 1,
)

function syncForm() {
  activeTab.value = "details"
  submitError.value = null
  exampleError.value = null
  deleteError.value = null
  mediaError.value = null
  imageRemoved.value = false
  conceptError.value = null
  operation.value = "idle"
  showNewConceptForm.value = false
  newConceptKey.value = ""
  newConceptDesc.value = ""
  conceptSearch.value = ""
  selectedConceptIds.value = []
  newExampleSentence.value = ""
  newExampleSource.value = ""
  initialExampleSentence.value = ""
  initialExampleSource.value = ""

  const current = effectiveSense.value
  if (props.mode === "edit" && current) {
    regionCode.value = current.region_code
    shortDefinition.value = current.short_definition
    definition.value = current.definition
    culturalNote.value = current.cultural_note ?? ""
    imageUrl.value = current.image_url ?? ""
    cefrLevel.value = current.cefr_level
    usageFrequency.value = current.usage_frequency
    isPrimary.value = current.is_primary
    isTabooOrVulgar.value = current.is_taboo_or_vulgar
    selectedConceptIds.value = [...current.concept_ids]
    localExamples.value = current.examples.map((ex: Example) => ({
      id_example: ex.id_example,
      sentence: ex.sentence,
      source: ex.source ?? "",
      isBusy: false,
    }))
  } else {
    regionCode.value = regions.value[0]?.code ?? ""
    shortDefinition.value = ""
    definition.value = ""
    culturalNote.value = ""
    imageUrl.value = ""
    cefrLevel.value = "B1"
    usageFrequency.value = "COMMON"
    isPrimary.value = false
    isTabooOrVulgar.value = false
    selectedConceptIds.value = []
    localExamples.value = []
  }
}

const conceptCatalog = ref<Record<number, SemanticConcept>>({})

const linkedConcepts = computed(() =>
  selectedConceptIds.value.map((id) => {
    const found = conceptCatalog.value[id]
    return (
      found ?? {
        id_concept: id,
        concept_key: `#${id}`,
        universal_description: "",
        linked_senses_count: 0,
      }
    )
  }),
)

const availableConcepts = computed(() =>
  concepts.value.filter((c) => !selectedConceptIds.value.includes(c.id_concept)),
)

async function loadConcepts(query = "") {
  isLoadingConcepts.value = true
  conceptError.value = null
  try {
    const loaded = (await api.dictionary.listConcepts(query.trim())) ?? []
    concepts.value = loaded
    const nextCatalog = { ...conceptCatalog.value }
    for (const item of loaded) {
      nextCatalog[item.id_concept] = item
    }
    conceptCatalog.value = nextCatalog
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to load semantic concepts."
  } finally {
    isLoadingConcepts.value = false
  }
}

async function handleToggleConcept(conceptId: number) {
  if (props.mode === "create") {
    if (selectedConceptIds.value.includes(conceptId)) {
      selectedConceptIds.value = selectedConceptIds.value.filter((id) => id !== conceptId)
    } else {
      selectedConceptIds.value = [...selectedConceptIds.value, conceptId]
    }
    return
  }

  const current = effectiveSense.value
  if (!current || isBusy.value) return
  operation.value = "mutating-concept"
  conceptError.value = null
  const isLinked = selectedConceptIds.value.includes(conceptId)
  try {
    if (isLinked) {
      await api.dictionary.unlinkSenseFromConcept(current.id_sense, conceptId)
      selectedConceptIds.value = selectedConceptIds.value.filter((id) => id !== conceptId)
    } else {
      await api.dictionary.linkSenseToConcept(current.id_sense, conceptId)
      selectedConceptIds.value = [...selectedConceptIds.value, conceptId]
    }
    emit("saved")
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to update concept link."
  } finally {
    operation.value = "idle"
  }
}

async function handleCreateConcept() {
  if (isBusy.value) return
  const key = newConceptKey.value.trim()
  const desc = newConceptDesc.value.trim()
  if (!key || !desc) {
    conceptError.value = "Concept key and description are required."
    return
  }
  operation.value = "creating-concept"
  conceptError.value = null
  try {
    const created = await api.dictionary.createConcept({
      concept_key: key,
      universal_description: desc,
    })
    concepts.value = [created, ...concepts.value]
    conceptCatalog.value = { ...conceptCatalog.value, [created.id_concept]: created }
    newConceptKey.value = ""
    newConceptDesc.value = ""
    showNewConceptForm.value = false
    if (props.mode === "create") {
      selectedConceptIds.value = [...selectedConceptIds.value, created.id_concept]
    } else if (effectiveSense.value) {
      await api.dictionary.linkSenseToConcept(effectiveSense.value.id_sense, created.id_concept)
      selectedConceptIds.value = [...selectedConceptIds.value, created.id_concept]
      emit("saved")
    }
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to create semantic concept."
  } finally {
    operation.value = "idle"
  }
}

function handleImageUpload(event: Event) {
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

  pendingCropFile.value = file
  cropDialogOpen.value = true
  input.value = ""
}

async function handleImageCropped(payload: { filename: string; bytes: number[] }) {
  if (isBusy.value) return
  operation.value = "uploading-image"
  mediaError.value = null
  try {
    const uploaded = await api.media.uploadImage("sense", payload.filename, payload.bytes)
    imageUrl.value = uploaded.url
    imageRemoved.value = false
  } catch (err) {
    mediaError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload image."
  } finally {
    operation.value = "idle"
    pendingCropFile.value = null
  }
}

function handleRemoveImage() {
  const hadSavedImage = Boolean(effectiveSense.value?.image_url?.trim())
  imageUrl.value = ""
  mediaError.value = null
  imageRemoved.value = hadSavedImage
}

async function ensureRegionsLoaded() {
  if (regions.value.length > 0 || isLoadingRegions.value) return
  isLoadingRegions.value = true
  try {
    regions.value = (await api.dictionary.listRegions()) ?? []
    if (props.mode === "create" && !regionCode.value && regions.value.length > 0) {
      regionCode.value = regions.value[0].code
    }
  } catch {
    // Non-fatal
  } finally {
    isLoadingRegions.value = false
  }
}

watch(
  () => [open.value, props.mode, effectiveSense.value?.id_sense] as const,
  ([isOpen, mode, senseId], prev) => {
    if (!isOpen) return
    const wasOpen = prev?.[0] ?? false
    const modeChanged = prev ? prev[1] !== mode : true
    const senseChanged = prev ? prev[2] !== senseId : true
    if (!wasOpen || modeChanged || senseChanged) {
      syncForm()
      void ensureRegionsLoaded()
      void loadConcepts()
    }
  },
  { immediate: true },
)

async function handleSubmit(submitForReview = true) {
  if (isBusy.value) return

  const trimmedRegion = regionCode.value.trim()
  const trimmedShort = shortDefinition.value.trim()
  const trimmedDef = definition.value.trim()

  if (!trimmedRegion) {
    activeTab.value = "details"
    submitError.value = "Region is required."
    return
  }
  if (!trimmedShort) {
    activeTab.value = "details"
    submitError.value = "Short definition is required."
    return
  }
  if (trimmedShort.length > 255) {
    activeTab.value = "details"
    submitError.value = "Short definition must be 255 characters or fewer."
    return
  }
  if (!trimmedDef) {
    activeTab.value = "details"
    submitError.value = "Full definition is required."
    return
  }

  if (props.mode === "create") {
    const trimmedExample = initialExampleSentence.value.trim()
    if (trimmedExample.length > 0 && trimmedExample.length < 5) {
      activeTab.value = "examples"
      submitError.value = "Initial example sentence must be at least 5 characters."
      return
    }

    operation.value = "saving"
    submitError.value = null
    try {
      const payload: CreateSenseRequest = {
        region_code: trimmedRegion,
        short_definition: trimmedShort,
        definition: trimmedDef,
        cultural_note: culturalNote.value.trim() || null,
        image_url: imageUrl.value.trim() || null,
        cefr_level: cefrLevel.value,
        usage_frequency: usageFrequency.value,
        is_primary: isPrimary.value,
        is_taboo_or_vulgar: isTabooOrVulgar.value,
        concept_ids:
          selectedConceptIds.value.length > 0 ? [...selectedConceptIds.value] : undefined,
        submit_for_review: submitForReview,
        examples:
          trimmedExample.length >= 5
            ? [
                {
                  sentence: trimmedExample,
                  source: initialExampleSource.value.trim() || null,
                },
              ]
            : undefined,
      }
      await api.dictionary.createSense(props.wordId, payload)
      emit("saved")
      open.value = false
    } catch (err) {
      submitError.value =
        err instanceof Error && err.message
          ? err.message
          : "Unable to create sense."
    } finally {
      operation.value = "idle"
    }
    return
  }

  const current = effectiveSense.value
  if (!current) return
  operation.value = "saving"
  submitError.value = null
  try {
    const payload: UpdateSenseRequest = {
      region_code: trimmedRegion,
      short_definition: trimmedShort,
      definition: trimmedDef,
      cultural_note: culturalNote.value.trim() || null,
      image_url: imageUrl.value.trim() || null,
      cefr_level: cefrLevel.value,
      usage_frequency: usageFrequency.value,
      is_primary: isPrimary.value,
      is_taboo_or_vulgar: isTabooOrVulgar.value,
    }
    await api.dictionary.updateSense(current.id_sense, payload)
    emit("saved")
    open.value = false
  } catch (err) {
    submitError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to update sense."
  } finally {
    operation.value = "idle"
  }
}

async function handleSaveExample(row: EditableExampleRow) {
  if (row.isBusy) return
  const trimmedSentence = row.sentence.trim()
  if (trimmedSentence.length < 5) {
    exampleError.value = "Example sentence must be at least 5 characters."
    return
  }

  row.isBusy = true
  exampleError.value = null
  try {
    const updated = await api.dictionary.updateExample(row.id_example, {
      sentence: trimmedSentence,
      source: row.source.trim() || null,
    })
    row.sentence = updated.sentence
    row.source = updated.source ?? ""
    emit("saved")
  } catch (err) {
    exampleError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to update example."
  } finally {
    row.isBusy = false
  }
}

async function handleRemoveExample(row: EditableExampleRow) {
  if (row.isBusy) return
  row.isBusy = true
  exampleError.value = null
  try {
    await api.dictionary.deleteExample(row.id_example)
    localExamples.value = localExamples.value.filter(
      (item) => item.id_example !== row.id_example,
    )
    emit("saved")
  } catch (err) {
    exampleError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to remove example."
  } finally {
    row.isBusy = false
  }
}

async function handleAddExample() {
  const current = effectiveSense.value
  if (!current || isBusy.value) return
  const trimmedSentence = newExampleSentence.value.trim()
  if (trimmedSentence.length < 5) {
    exampleError.value = "Example sentence must be at least 5 characters."
    return
  }

  operation.value = "mutating-example"
  exampleError.value = null
  try {
    const created = await api.dictionary.createExample(current.id_sense, {
      sentence: trimmedSentence,
      source: newExampleSource.value.trim() || null,
    })
    localExamples.value.push({
      id_example: created.id_example,
      sentence: created.sentence,
      source: created.source ?? "",
      isBusy: false,
    })
    newExampleSentence.value = ""
    newExampleSource.value = ""
    emit("saved")
  } catch (err) {
    exampleError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to add example."
  } finally {
    operation.value = "idle"
  }
}

async function handleConfirmDeleteSense() {
  const current = effectiveSense.value
  if (!current || isBusy.value || !canDeleteSense.value) return
  operation.value = "deleting"
  deleteError.value = null
  try {
    await api.dictionary.deleteSense(current.id_sense)
    emit("saved")
    open.value = false
  } catch (err) {
    deleteError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to delete sense."
  } finally {
    operation.value = "idle"
  }
}
</script>

<template>
  <AppDialog
    v-model:open="open"
    :title="dialogTitle"
    :description="dialogDescription"
    size="lg"
  >
    <form class="flex flex-col gap-5" novalidate @submit.prevent="handleSubmit(true)">
      <!-- Hairline-underline tab bar -->
      <div
        role="tablist"
        aria-label="Sense editor sections"
        class="border-b border-light flex gap-6 overflow-x-auto"
      >
        <button
          v-for="tab in SENSE_TABS"
          :key="tab.id"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          class="shrink-0 flex items-center gap-1.5 pb-2.5 border-b-2 -mb-px bg-transparent rounded-none text-sm cursor-pointer transition-colors"
          :class="
            activeTab === tab.id
              ? 'border-main text-main font-bold'
              : 'border-transparent text-dull hover:text-main'
          "
          @click="activeTab = tab.id"
        >
          <span class="text-xs tabular-nums text-dull">{{ tab.num }}</span>
          <span>{{ tab.label }}</span>
        </button>
      </div>

      <!-- Tab 01: Details -->
      <div v-show="activeTab === 'details'" role="tabpanel" class="flex flex-col gap-4">
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <FormField id="sense-region" label="Region">
            <select
              id="sense-region"
              v-model="regionCode"
              class="field w-full bg-white"
              :disabled="isSaving || isLoadingRegions"
            >
              <option value="" disabled>Select region</option>
              <option v-for="region in regions" :key="region.code" :value="region.code">
                {{ region.name }}
              </option>
            </select>
          </FormField>

          <FormField id="sense-cefr" label="CEFR level">
            <select
              id="sense-cefr"
              v-model="cefrLevel"
              class="field w-full bg-white"
              :disabled="isSaving"
            >
              <option v-for="level in CEFR_OPTIONS" :key="level" :value="level">
                {{ level }}
              </option>
            </select>
          </FormField>

          <FormField id="sense-frequency" label="Usage frequency">
            <select
              id="sense-frequency"
              v-model="usageFrequency"
              class="field w-full bg-white"
              :disabled="isSaving"
            >
              <option v-for="freq in FREQUENCY_OPTIONS" :key="freq.value" :value="freq.value">
                {{ freq.label }}
              </option>
            </select>
          </FormField>
        </div>

        <FormField id="sense-short-def" label="Short definition">
          <input
            id="sense-short-def"
            v-model="shortDefinition"
            type="text"
            maxlength="255"
            required
            class="field w-full bg-white"
            placeholder="Concise gloss (max 255 characters)..."
            :disabled="isSaving"
          />
        </FormField>

        <FormField id="sense-definition" label="Full definition">
          <textarea
            id="sense-definition"
            v-model="definition"
            rows="3"
            required
            class="field !h-auto min-h-24 py-3 w-full bg-white resize-none auto-grow-textarea"
            placeholder="Detailed semantic explanation..."
            :disabled="isSaving"
          />
        </FormField>

        <FormField id="sense-cultural-note" label="Cultural note (optional)">
          <textarea
            id="sense-cultural-note"
            v-model="culturalNote"
            rows="2"
            class="field !h-auto min-h-20 py-3 w-full bg-white resize-none auto-grow-textarea"
            placeholder="Register, pragmatics, or cultural context..."
            :disabled="isSaving"
          />
        </FormField>

        <div class="flex flex-wrap items-center gap-6 pt-1">
          <label class="inline-flex items-center gap-2 text-sm text-main cursor-pointer">
            <input
              v-model="isPrimary"
              type="checkbox"
              class="size-4 accent-black rounded-none"
              :disabled="isSaving"
            />
            <span>Primary sense</span>
          </label>

          <label class="inline-flex items-center gap-2 text-sm text-main cursor-pointer">
            <input
              v-model="isTabooOrVulgar"
              type="checkbox"
              class="size-4 accent-black rounded-none"
              :disabled="isSaving"
            />
            <span>Taboo or vulgar register</span>
          </label>
        </div>
      </div>

      <!-- Tab 02: Examples -->
      <div v-show="activeTab === 'examples'" role="tabpanel" class="flex flex-col gap-4">
        <div
          v-if="mode === 'create'"
          class="flex flex-col gap-3"
        >
          <p class="section-label !mb-0">Initial example (optional)</p>
          <div class="grid grid-cols-1 sm:grid-cols-[1fr_200px] gap-3">
            <input
              v-model="initialExampleSentence"
              type="text"
              class="field w-full bg-white"
              aria-label="Initial example sentence"
              placeholder="Example sentence (min 5 characters)..."
              :disabled="isSaving"
            />
            <input
              v-model="initialExampleSource"
              type="text"
              class="field w-full bg-white"
              aria-label="Initial example source"
              placeholder="Source (optional)"
              :disabled="isSaving"
            />
          </div>
        </div>

        <section v-else-if="effectiveSense" class="flex flex-col gap-4">
          <div
            v-if="exampleError"
            role="alert"
            class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
          >
            {{ exampleError }}
          </div>

          <ul v-if="localExamples.length > 0" class="flex flex-col gap-3">
            <li
              v-for="row in localExamples"
              :key="row.id_example"
              class="border border-light bg-ground p-3 flex flex-col gap-2 rounded-none"
            >
              <div class="grid grid-cols-1 sm:grid-cols-[1fr_180px] gap-2">
                <input
                  v-model="row.sentence"
                  type="text"
                  class="field !h-10 text-sm w-full bg-white"
                  aria-label="Example sentence"
                  :disabled="row.isBusy"
                />
                <input
                  v-model="row.source"
                  type="text"
                  class="field !h-10 text-sm w-full bg-white"
                  aria-label="Example source"
                  placeholder="Source (optional)"
                  :disabled="row.isBusy"
                />
              </div>
              <div class="flex items-center justify-end gap-2">
                <button
                  type="button"
                  class="button-side button--small bg-white cursor-pointer"
                  :disabled="row.isBusy"
                  @click="handleRemoveExample(row)"
                >
                  Remove
                </button>
                <button
                  type="button"
                  class="button-main button--small cursor-pointer"
                  :disabled="row.isBusy"
                  @click="handleSaveExample(row)"
                >
                  Save
                </button>
              </div>
            </li>
          </ul>
          <p v-else class="text-xs text-dull">No examples recorded for this sense yet.</p>

          <div class="border border-light bg-white p-3 flex flex-col gap-2 rounded-none">
            <p class="text-xs font-bold text-dull">Add example</p>
            <div class="grid grid-cols-1 sm:grid-cols-[1fr_180px_auto] gap-2 items-center">
              <input
                v-model="newExampleSentence"
                type="text"
                class="field !h-10 text-sm w-full bg-white"
                aria-label="New example sentence"
                placeholder="New example sentence (min 5 chars)..."
                :disabled="isAddingExample"
              />
              <input
                v-model="newExampleSource"
                type="text"
                class="field !h-10 text-sm w-full bg-white"
                aria-label="New example source"
                placeholder="Source (optional)"
                :disabled="isAddingExample"
              />
              <button
                type="button"
                class="button-main button--small cursor-pointer"
                :disabled="isAddingExample"
                @click="handleAddExample"
              >
                {{ isAddingExample ? "Adding..." : "Add" }}
              </button>
            </div>
          </div>
        </section>
      </div>

      <!-- Tab 03: Media & Concepts -->
      <div v-show="activeTab === 'media'" role="tabpanel" class="flex flex-col gap-4">
        <div class="border border-light bg-ground p-4 flex flex-col gap-3 rounded-none">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-bold text-main">Sense image</span>
            <button
              v-if="imageUrl"
              type="button"
              class="text-xs font-bold text-main underline bg-transparent cursor-pointer"
              :disabled="isSaving || isUploadingImage"
              @click="handleRemoveImage"
            >
              Remove Image
            </button>
          </div>
          <img
            v-if="imageUrl"
            :src="imageUrl"
            alt="Sense preview"
            class="w-full max-w-xs aspect-video border border-light object-cover rounded-none"
          />
          <p v-if="imageRemoved" class="text-xs text-dull">
            Image marked for removal — save changes to apply.
          </p>
          <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer w-fit">
            <Upload class="size-4" />
            <span>
              {{
                isUploadingImage
                  ? "Uploading..."
                  : imageUrl
                    ? "Replace Image"
                    : "Upload Image"
              }}
            </span>
            <input
              type="file"
              accept="image/*"
              class="sr-only"
              :disabled="isSaving || isUploadingImage"
              @change="handleImageUpload"
            />
          </label>
          <p v-if="mediaError" role="alert" class="text-xs font-medium text-main">
            {{ mediaError }}
          </p>
        </div>

        <section class="border border-light bg-ground p-4 flex flex-col gap-3 rounded-none">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p class="text-sm font-bold text-main">Semantic concepts (heteronyms)</p>
              <p class="text-xs text-dull">
                Link or unlink universal concepts to connect regional equivalents.
              </p>
            </div>
            <button
              type="button"
              class="button-side button--small bg-white cursor-pointer"
              @click="showNewConceptForm = !showNewConceptForm"
            >
              {{ showNewConceptForm ? "Cancel new concept" : "+ New concept" }}
            </button>
          </div>

          <div v-if="showNewConceptForm" class="border border-light bg-white p-3 flex flex-col gap-2">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <input
                v-model="newConceptKey"
                type="text"
                class="field !h-10 text-sm w-full bg-white"
                placeholder="Concept key (e.g. street_market)"
                :disabled="isCreatingConcept"
              />
              <input
                v-model="newConceptDesc"
                type="text"
                class="field !h-10 text-sm w-full bg-white"
                placeholder="Universal description"
                :disabled="isCreatingConcept"
              />
            </div>
            <div class="flex justify-end">
              <button
                type="button"
                class="button-main button--small cursor-pointer"
                :disabled="isCreatingConcept"
                @click="handleCreateConcept"
              >
                {{ isCreatingConcept ? "Creating..." : "Create & Link" }}
              </button>
            </div>
          </div>

          <div class="flex gap-2">
            <input
              v-model="conceptSearch"
              type="text"
              class="field !h-10 text-sm w-full bg-white"
              placeholder="Search concepts..."
              @keyup.enter.prevent="loadConcepts(conceptSearch)"
            />
            <button
              type="button"
              class="button-side button--small bg-white inline-flex items-center gap-1.5 cursor-pointer shrink-0"
              :disabled="isLoadingConcepts"
              @click="loadConcepts(conceptSearch)"
            >
              <Search class="size-3.5" />
              <span>Search</span>
            </button>
          </div>

          <p v-if="conceptError" role="alert" class="text-xs font-medium text-main">
            {{ conceptError }}
          </p>

          <!-- Linked concepts -->
          <div class="flex flex-col gap-2">
            <p class="text-xs font-bold text-main tabular-nums">
              Linked concepts ({{ linkedConcepts.length }})
            </p>
            <div v-if="linkedConcepts.length > 0" class="flex flex-col gap-2">
              <div
                v-for="c in linkedConcepts"
                :key="c.id_concept"
                class="bg-main text-white px-3 py-2 flex items-center justify-between gap-2 rounded-none"
              >
                <div class="min-w-0 flex flex-col">
                  <span class="text-xs font-bold truncate">{{ c.concept_key }}</span>
                  <span v-if="c.universal_description" class="text-xs text-white/80 truncate">
                    {{ c.universal_description }}
                  </span>
                </div>
                <button
                  type="button"
                  aria-label="Unlink concept"
                  class="px-2 py-0.5 text-sm font-bold bg-transparent text-white hover:opacity-75 cursor-pointer shrink-0 rounded-none"
                  :disabled="isMutatingConcept"
                  @click="handleToggleConcept(c.id_concept)"
                >
                  ×
                </button>
              </div>
            </div>
            <p v-else class="text-xs text-dull">No concepts linked yet.</p>
          </div>

          <!-- Available concepts -->
          <div class="flex flex-col gap-2 pt-2 border-t border-light">
            <p class="text-xs font-bold text-main">Available concepts</p>
            <div v-if="availableConcepts.length > 0" class="flex flex-col gap-2 max-h-56 overflow-y-auto">
              <div
                v-for="c in availableConcepts"
                :key="c.id_concept"
                class="bg-white border border-light px-3 py-2 flex items-center justify-between gap-2 rounded-none"
              >
                <div class="min-w-0 flex flex-col">
                  <span class="text-xs font-bold text-main truncate">{{ c.concept_key }}</span>
                  <span v-if="c.universal_description" class="text-xs text-dull truncate">
                    {{ c.universal_description }}
                  </span>
                </div>
                <button
                  type="button"
                  class="button-side button--small cursor-pointer shrink-0"
                  :disabled="isMutatingConcept"
                  @click="handleToggleConcept(c.id_concept)"
                >
                  + Link
                </button>
              </div>
            </div>
            <p v-else-if="!isLoadingConcepts" class="text-xs text-dull">
              No available concepts match your search.
            </p>
          </div>
        </section>
      </div>

      <!-- Persistent validation / delete alerts -->
      <div
        v-if="submitError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
      >
        {{ submitError }}
      </div>
      <div
        v-if="deleteError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
      >
        {{ deleteError }}
      </div>

      <!-- Persistent footer -->
      <div class="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-light">
        <div
          v-if="mode === 'edit' && effectiveSense && allowDelete"
          class="flex flex-wrap items-center gap-2"
        >
          <template v-if="!confirmDeleteOpen">
            <button
              type="button"
              class="button-side button--small bg-white cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="!canDeleteSense || isDeletingSense || isSaving"
              :title="canDeleteSense ? 'Delete sense' : 'A word must keep at least one sense.'"
              @click="confirmDeleteOpen = true"
            >
              Delete Sense
            </button>
            <span v-if="!canDeleteSense" class="text-xs text-dull">
              A word must keep at least one sense.
            </span>
          </template>
          <template v-else>
            <button
              type="button"
              class="button-side button--small bg-white cursor-pointer"
              :disabled="isDeletingSense"
              @click="confirmDeleteOpen = false"
            >
              Cancel Delete
            </button>
            <button
              type="button"
              class="button-main button--small cursor-pointer"
              :disabled="isDeletingSense"
              @click="handleConfirmDeleteSense"
            >
              {{ isDeletingSense ? "Deleting..." : "Confirm Delete" }}
            </button>
          </template>
        </div>
        <div v-else />

        <div class="flex flex-wrap items-center justify-end gap-3">
          <button
            type="button"
            class="button-side button--small cursor-pointer"
            :disabled="isSaving"
            @click="open = false"
          >
            Cancel
          </button>
          <button
            v-if="mode === 'create'"
            type="button"
            class="button-side button--small cursor-pointer"
            :disabled="isSaving"
            @click="handleSubmit(false)"
          >
            Save as Draft
          </button>
          <button
            type="submit"
            class="button-main button--small cursor-pointer"
            :disabled="isSaving"
          >
            {{
              isSaving
                ? "Saving..."
                : mode === "create"
                  ? isAdmin
                    ? "Publish Sense"
                    : "Submit Proposal"
                  : "Save Changes"
            }}
          </button>
        </div>
      </div>
    </form>
  </AppDialog>

  <ImageCropDialog
    v-model:open="cropDialogOpen"
    :file="pendingCropFile"
    @cropped="handleImageCropped"
  />
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
