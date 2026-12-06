<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import AppDialog from "@/components/ui/AppDialog.vue"
import type {
  CreateSenseRequest,
  Example,
  Region,
  SenseDetail,
  UpdateSenseRequest,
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
    totalSenses?: number
  }>(),
  {
    sense: null,
    totalSenses: 1,
  },
)

const emit = defineEmits<{
  saved: []
}>()

const regionCode = ref("")
const shortDefinition = ref("")
const definition = ref("")
const culturalNote = ref("")
const cefrLevel = ref("B1")
const usageFrequency = ref("COMMON")
const isPrimary = ref(false)
const isTabooOrVulgar = ref(false)

// Initial example fields (create mode)
const initialExampleSentence = ref("")
const initialExampleSource = ref("")

// Inline examples state (edit mode)
const localExamples = ref<EditableExampleRow[]>([])
const newExampleSentence = ref("")
const newExampleSource = ref("")
const isAddingExample = ref(false)
const exampleError = ref<string | null>(null)

// Delete sense state (edit mode)
const confirmDeleteOpen = ref(false)
const isDeletingSense = ref(false)
const deleteError = ref<string | null>(null)

const regions = ref<Region[]>([])
const isLoadingRegions = ref(false)
const isSaving = ref(false)
const submitError = ref<string | null>(null)

const dialogTitle = computed(() =>
  props.mode === "create" ? "Add Sense" : "Edit Sense",
)
const dialogDescription = computed(() =>
  props.mode === "create"
    ? "Add a regional meaning, CEFR level, and optional usage example to this entry."
    : "Update this regional sense, manage its examples, or remove it from the entry.",
)
const canDeleteSense = computed(() => (props.totalSenses ?? 1) > 1)

function syncForm() {
  submitError.value = null
  exampleError.value = null
  deleteError.value = null
  confirmDeleteOpen.value = false
  newExampleSentence.value = ""
  newExampleSource.value = ""
  initialExampleSentence.value = ""
  initialExampleSource.value = ""

  if (props.mode === "edit" && props.sense) {
    regionCode.value = props.sense.region_code ?? ""
    shortDefinition.value = props.sense.short_definition ?? ""
    definition.value = props.sense.definition ?? ""
    culturalNote.value = props.sense.cultural_note ?? ""
    cefrLevel.value = props.sense.cefr_level || "B1"
    usageFrequency.value = props.sense.usage_frequency || "COMMON"
    isPrimary.value = Boolean(props.sense.is_primary)
    isTabooOrVulgar.value = Boolean(props.sense.is_taboo_or_vulgar)
    localExamples.value = (props.sense.examples ?? []).map((ex: Example) => ({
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
    cefrLevel.value = "B1"
    usageFrequency.value = "COMMON"
    isPrimary.value = false
    isTabooOrVulgar.value = false
    localExamples.value = []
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
  () => [open.value, props.mode, props.sense?.id_sense] as const,
  ([isOpen]) => {
    if (isOpen) {
      syncForm()
      void ensureRegionsLoaded()
    }
  },
  { immediate: true },
)

async function handleSubmit() {
  if (isSaving.value) return

  const trimmedRegion = regionCode.value.trim()
  const trimmedShort = shortDefinition.value.trim()
  const trimmedDef = definition.value.trim()

  if (!trimmedRegion) {
    submitError.value = "Region is required."
    return
  }
  if (!trimmedShort) {
    submitError.value = "Short definition is required."
    return
  }
  if (trimmedShort.length > 255) {
    submitError.value = "Short definition must be 255 characters or fewer."
    return
  }
  if (!trimmedDef) {
    submitError.value = "Full definition is required."
    return
  }

  if (props.mode === "create") {
    const trimmedExample = initialExampleSentence.value.trim()
    if (trimmedExample.length > 0 && trimmedExample.length < 5) {
      submitError.value = "Initial example sentence must be at least 5 characters."
      return
    }

    isSaving.value = true
    submitError.value = null
    try {
      const payload: CreateSenseRequest = {
        region_code: trimmedRegion,
        short_definition: trimmedShort,
        definition: trimmedDef,
        cultural_note: culturalNote.value.trim() || null,
        cefr_level: cefrLevel.value,
        usage_frequency: usageFrequency.value,
        is_primary: isPrimary.value,
        is_taboo_or_vulgar: isTabooOrVulgar.value,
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
      isSaving.value = false
    }
    return
  }

  if (!props.sense) return
  isSaving.value = true
  submitError.value = null
  try {
    const payload: UpdateSenseRequest = {
      region_code: trimmedRegion,
      short_definition: trimmedShort,
      definition: trimmedDef,
      cultural_note: culturalNote.value.trim() || null,
      cefr_level: cefrLevel.value,
      usage_frequency: usageFrequency.value,
      is_primary: isPrimary.value,
      is_taboo_or_vulgar: isTabooOrVulgar.value,
    }
    await api.dictionary.updateSense(props.sense.id_sense, payload)
    emit("saved")
    open.value = false
  } catch (err) {
    submitError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to update sense."
  } finally {
    isSaving.value = false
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
  if (!props.sense || isAddingExample.value) return
  const trimmedSentence = newExampleSentence.value.trim()
  if (trimmedSentence.length < 5) {
    exampleError.value = "Example sentence must be at least 5 characters."
    return
  }

  isAddingExample.value = true
  exampleError.value = null
  try {
    const created = await api.dictionary.createExample(props.sense.id_sense, {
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
    isAddingExample.value = false
  }
}

async function handleConfirmDeleteSense() {
  if (!props.sense || isDeletingSense.value || !canDeleteSense.value) return
  isDeletingSense.value = true
  deleteError.value = null
  try {
    await api.dictionary.deleteSense(props.sense.id_sense)
    emit("saved")
    open.value = false
  } catch (err) {
    deleteError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to delete sense."
  } finally {
    isDeletingSense.value = false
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
    <div class="flex flex-col gap-6">
      <form class="flex flex-col gap-4" novalidate @submit.prevent="handleSubmit">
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

        <!-- Optional initial example in create mode -->
        <div
          v-if="mode === 'create'"
          class="border-t border-light pt-4 flex flex-col gap-3"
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

        <div
          v-if="submitError"
          role="alert"
          class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
        >
          {{ submitError }}
        </div>

        <div class="flex items-center justify-end gap-3 pt-2 border-t border-light">
          <button
            type="button"
            class="button-side button--small cursor-pointer"
            :disabled="isSaving"
            @click="open = false"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="button-main button--small cursor-pointer"
            :disabled="isSaving"
          >
            {{ isSaving ? "Saving..." : mode === "create" ? "Create Sense" : "Save Sense" }}
          </button>
        </div>
      </form>

      <!-- Inline Examples management (edit mode) -->
      <section v-if="mode === 'edit' && sense" class="border-t border-light pt-5 flex flex-col gap-4">
        <p class="section-label !mb-0">Examples</p>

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

      <!-- Delete Sense (edit mode) -->
      <section v-if="mode === 'edit' && sense" class="border-t border-light pt-5 flex flex-col gap-3">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div class="flex flex-col gap-0.5">
            <p class="text-sm font-bold text-main">Delete sense</p>
            <p class="text-xs text-dull">
              {{
                canDeleteSense
                  ? "Permanently remove this regional sense and its examples."
                  : "A word must keep at least one sense."
              }}
            </p>
          </div>

          <div v-if="!confirmDeleteOpen" class="shrink-0">
            <button
              type="button"
              class="button-side button--small bg-white cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="!canDeleteSense || isDeletingSense"
              @click="confirmDeleteOpen = true"
            >
              Delete Sense
            </button>
          </div>

          <div v-else class="flex items-center gap-2 shrink-0">
            <button
              type="button"
              class="button-side button--small bg-white cursor-pointer"
              :disabled="isDeletingSense"
              @click="confirmDeleteOpen = false"
            >
              Cancel
            </button>
            <button
              type="button"
              class="button-main button--small cursor-pointer"
              :disabled="isDeletingSense"
              @click="handleConfirmDeleteSense"
            >
              {{ isDeletingSense ? "Deleting..." : "Confirm Delete" }}
            </button>
          </div>
        </div>

        <div
          v-if="deleteError"
          role="alert"
          class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
        >
          {{ deleteError }}
        </div>
      </section>
    </div>
  </AppDialog>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
