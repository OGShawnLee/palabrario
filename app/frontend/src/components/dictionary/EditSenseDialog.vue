<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "@/api"
import SenseDetailsTab from "@/components/dictionary/SenseDetailsTab.vue"
import SenseExamplesTab from "@/components/dictionary/SenseExamplesTab.vue"
import SenseMediaConceptsTab from "@/components/dictionary/SenseMediaConceptsTab.vue"
import AppDialog from "@/components/ui/AppDialog.vue"
import { useAuth } from "@/composables/useAuth"
import {
  AccountRole,
  type CreateSenseRequest,
  type Region,
  type SenseDetail,
  type SenseQuorumDetail,
  type UpdateSenseRequest,
} from "@bindings/palabrario/pkg/models/index.js"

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

const effectiveSense = computed(() => {
  const src = props.sense ?? props.proposal?.proposal
  if (!src) return null
  return {
    id_sense: src.id_sense,
    region_code: src.region_code ?? "",
    short_definition: src.short_definition ?? "",
    definition: src.definition ?? "",
    cultural_note: src.cultural_note ?? null,
    image_url: src.image_url ?? null,
    cefr_level: src.cefr_level || "B1",
    usage_frequency: src.usage_frequency || "COMMON",
    is_primary: props.sense ? Boolean(props.sense.is_primary) : false,
    is_taboo_or_vulgar: Boolean(src.is_taboo_or_vulgar),
    examples: (props.sense ? props.sense.examples : props.proposal?.examples) ?? [],
    concept_ids: src.concept_ids ?? [],
  }
})

type SenseTab = "details" | "examples" | "media"

const SENSE_TABS: Array<{ id: SenseTab; num: string; label: string }> = [
  { id: "details", num: "01", label: "Details" },
  { id: "examples", num: "02", label: "Examples" },
  { id: "media", num: "03", label: "Media & Concepts" },
]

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
const confirmDeleteOpen = computed({
  get: () => operation.value === "confirming-delete" || operation.value === "deleting",
  set: (val: boolean) => {
    if (operation.value === "deleting") return
    operation.value = val ? "confirming-delete" : "idle"
  },
})
const isDeletingSense = computed(() => operation.value === "deleting")

const activeTab = ref<SenseTab>("details")
const regionCode = ref("")
const shortDefinition = ref("")
const definition = ref("")
const culturalNote = ref("")
const cefrLevel = ref("B1")
const usageFrequency = ref("COMMON")
const isPrimary = ref(false)
const isTabooOrVulgar = ref(false)
const imageUrl = ref("")
const imageRemoved = ref(false)
const selectedConceptIds = ref<number[]>([])
const initialExampleSentence = ref("")
const initialExampleSource = ref("")

const regions = ref<Region[]>([])
const isLoadingRegions = ref(false)
const submitError = ref<string | null>(null)
const deleteError = ref<string | null>(null)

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

const submitLabel = computed(() => {
  if (isSaving.value) return "Saving..."
  if (props.mode === "create") return isAdmin.value ? "Publish Sense" : "Submit Proposal"
  return "Save Changes"
})

function syncForm() {
  activeTab.value = "details"
  submitError.value = null
  deleteError.value = null
  imageRemoved.value = false
  operation.value = "idle"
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
  }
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
    }
  },
  { immediate: true },
)

function validateSenseDetails(region: string, shortDef: string, fullDef: string): string | null {
  if (!region) return "Region is required."
  if (!shortDef) return "Short definition is required."
  if (shortDef.length > 255) return "Short definition must be 255 characters or fewer."
  if (!fullDef) return "Full definition is required."
  return null
}

async function runSaveSense(action: () => Promise<unknown>, fallbackMessage: string) {
  operation.value = "saving"
  submitError.value = null
  try {
    await action()
    emit("saved")
    open.value = false
  } catch (err) {
    submitError.value = err instanceof Error && err.message ? err.message : fallbackMessage
  } finally {
    operation.value = "idle"
  }
}

async function handleSubmit(submitForReview = true) {
  if (isBusy.value) return

  const trimmedRegion = regionCode.value.trim()
  const trimmedShort = shortDefinition.value.trim()
  const trimmedDef = definition.value.trim()

  const detailValidationError = validateSenseDetails(trimmedRegion, trimmedShort, trimmedDef)
  if (detailValidationError) {
    activeTab.value = "details"
    submitError.value = detailValidationError
    return
  }

  const basePayload: UpdateSenseRequest = {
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

  if (props.mode === "create") {
    const trimmedExample = initialExampleSentence.value.trim()
    if (trimmedExample.length > 0 && trimmedExample.length < 5) {
      activeTab.value = "examples"
      submitError.value = "Initial example sentence must be at least 5 characters."
      return
    }

    const payload: CreateSenseRequest = {
      ...basePayload,
      concept_ids:
        selectedConceptIds.value.length > 0 ? [...selectedConceptIds.value] : undefined,
      submit_for_review: submitForReview,
      examples:
        trimmedExample.length >= 5
          ? [{ sentence: trimmedExample, source: initialExampleSource.value.trim() || null }]
          : undefined,
    }
    await runSaveSense(
      () => api.dictionary.createSense(props.wordId, payload),
      "Unable to create sense.",
    )
    return
  }

  const current = effectiveSense.value
  if (!current) return
  await runSaveSense(
    () => api.dictionary.updateSense(current.id_sense, basePayload),
    "Unable to update sense.",
  )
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
      err instanceof Error && err.message ? err.message : "Unable to delete sense."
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
      <SenseDetailsTab
        v-show="activeTab === 'details'"
        v-model:region-code="regionCode"
        v-model:cefr-level="cefrLevel"
        v-model:usage-frequency="usageFrequency"
        v-model:short-definition="shortDefinition"
        v-model:definition="definition"
        v-model:cultural-note="culturalNote"
        v-model:is-primary="isPrimary"
        v-model:is-taboo-or-vulgar="isTabooOrVulgar"
        :regions="regions"
        :is-loading-regions="isLoadingRegions"
        :is-saving="isSaving"
      />

      <!-- Tab 02: Examples -->
      <SenseExamplesTab
        v-show="activeTab === 'examples'"
        v-model:initial-example-sentence="initialExampleSentence"
        v-model:initial-example-source="initialExampleSource"
        :open="open"
        :mode="mode"
        :sense-id="effectiveSense?.id_sense ?? null"
        :initial-examples="effectiveSense?.examples ?? []"
        :is-saving="isSaving"
        :is-busy="isBusy"
        :is-adding-example="operation === 'mutating-example'"
        @saved="emit('saved')"
        @operation-change="operation = $event"
      />

      <!-- Tab 03: Media & Concepts -->
      <SenseMediaConceptsTab
        v-show="activeTab === 'media'"
        v-model:image-url="imageUrl"
        v-model:image-removed="imageRemoved"
        v-model:selected-concept-ids="selectedConceptIds"
        :open="open"
        :mode="mode"
        :sense-id="effectiveSense?.id_sense ?? null"
        :saved-image-url="effectiveSense?.image_url ?? null"
        :is-saving="isSaving"
        :is-busy="isBusy"
        :is-uploading-image="operation === 'uploading-image'"
        :is-mutating-concept="operation === 'mutating-concept'"
        :is-creating-concept="operation === 'creating-concept'"
        @saved="emit('saved')"
        @operation-change="operation = $event"
      />

      <!-- Persistent validation / delete alerts -->
      <div
        v-for="(msg, idx) in [submitError, deleteError].filter(Boolean)"
        :key="idx"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
      >
        {{ msg }}
      </div>

      <!-- Persistent footer -->
      <div class="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-light">
        <div v-if="mode === 'edit' && effectiveSense && allowDelete" class="flex flex-wrap items-center gap-2">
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
            <span v-if="!canDeleteSense" class="text-xs text-dull">A word must keep at least one sense.</span>
          </template>
          <template v-else>
            <button type="button" class="button-side button--small bg-white cursor-pointer" :disabled="isDeletingSense" @click="confirmDeleteOpen = false">
              Cancel Delete
            </button>
            <button type="button" class="button-main button--small cursor-pointer" :disabled="isDeletingSense" @click="handleConfirmDeleteSense">
              {{ isDeletingSense ? "Deleting..." : "Confirm Delete" }}
            </button>
          </template>
        </div>
        <div v-else />

        <div class="flex flex-wrap items-center justify-end gap-3">
          <button type="button" class="button-side button--small cursor-pointer" :disabled="isSaving" @click="open = false">
            Cancel
          </button>
          <button v-if="mode === 'create'" type="button" class="button-side button--small cursor-pointer" :disabled="isSaving" @click="handleSubmit(false)">
            Save as Draft
          </button>
          <button type="submit" class="button-main button--small cursor-pointer" :disabled="isSaving">
            {{ submitLabel }}
          </button>
        </div>
      </div>
    </form>
  </AppDialog>
</template>
