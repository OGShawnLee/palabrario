<script setup lang="ts">
import { ref, watch } from "vue"
import { api } from "@/api"
import type { Example } from "@bindings/palabrario/pkg/models/index.js"

interface EditableExampleRow {
  id_example: number
  sentence: string
  source: string
  isBusy: boolean
}

const props = defineProps<{
  open: boolean
  mode: "edit" | "create"
  senseId: number | null
  initialExamples: Example[]
  isSaving: boolean
  isBusy: boolean
  isAddingExample: boolean
}>()

const emit = defineEmits<{
  saved: []
  "operation-change": [operation: "idle" | "mutating-example"]
}>()

const initialExampleSentence = defineModel<string>("initialExampleSentence", { required: true })
const initialExampleSource = defineModel<string>("initialExampleSource", { required: true })

const localExamples = ref<EditableExampleRow[]>([])
const newExampleSentence = ref("")
const newExampleSource = ref("")
const exampleError = ref<string | null>(null)

function syncExamples() {
  exampleError.value = null
  newExampleSentence.value = ""
  newExampleSource.value = ""
  if (props.mode === "edit" && props.senseId !== null) {
    localExamples.value = props.initialExamples.map((ex) => ({
      id_example: ex.id_example,
      sentence: ex.sentence,
      source: ex.source ?? "",
      isBusy: false,
    }))
  } else {
    localExamples.value = []
  }
}

watch(
  () => [props.open, props.mode, props.senseId] as const,
  ([isOpen, mode, senseId], prev) => {
    if (!isOpen) return
    const wasOpen = prev?.[0] ?? false
    const modeChanged = prev ? prev[1] !== mode : true
    const senseChanged = prev ? prev[2] !== senseId : true
    if (!wasOpen || modeChanged || senseChanged) {
      syncExamples()
    }
  },
  { immediate: true },
)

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
      err instanceof Error && err.message ? err.message : "Unable to update example."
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
      err instanceof Error && err.message ? err.message : "Unable to remove example."
  } finally {
    row.isBusy = false
  }
}

async function handleAddExample() {
  if (props.senseId === null || props.isBusy) return
  const trimmedSentence = newExampleSentence.value.trim()
  if (trimmedSentence.length < 5) {
    exampleError.value = "Example sentence must be at least 5 characters."
    return
  }

  emit("operation-change", "mutating-example")
  exampleError.value = null
  try {
    const created = await api.dictionary.createExample(props.senseId, {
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
      err instanceof Error && err.message ? err.message : "Unable to add example."
  } finally {
    emit("operation-change", "idle")
  }
}
</script>

<template>
  <div role="tabpanel" class="flex flex-col gap-4">
    <div v-if="mode === 'create'" class="flex flex-col gap-3">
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

    <section v-else-if="senseId !== null" class="flex flex-col gap-4">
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
</template>
