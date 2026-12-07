<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Check } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import AppDialog from "@/components/ui/AppDialog.vue"
import type { ContentReport } from "@bindings/palabrario/pkg/models/index.js"

type ReportTargetType = "WORD" | "SENSE" | "EXAMPLE"
type ReportReason =
  | "INACCURATE"
  | "OFFENSIVE_UNMARKED"
  | "SPAM_OR_VANDALISM"
  | "DUPLICATE"
  | "OTHER"

const REPORT_REASONS: Array<{ value: ReportReason; label: string; description: string }> = [
  {
    value: "INACCURATE",
    label: "Inaccurate",
    description: "Definition, part of speech, or regional attribution is incorrect.",
  },
  {
    value: "OFFENSIVE_UNMARKED",
    label: "Unmarked offensive content",
    description: "Contains vulgar, offensive, or taboo language without a warning.",
  },
  {
    value: "SPAM_OR_VANDALISM",
    label: "Spam or vandalism",
    description: "Promotional text, nonsense, or intentional distortion.",
  },
  {
    value: "DUPLICATE",
    label: "Duplicate",
    description: "Repeats an identical sense or entry already in the dictionary.",
  },
  {
    value: "OTHER",
    label: "Other",
    description: "Another editorial or quality issue not listed above.",
  },
]

const open = defineModel<boolean>("open", { default: false })

const props = withDefaults(
  defineProps<{
    targetType: ReportTargetType
    wordId?: number | null
    senseId?: number | null
    exampleId?: number | null
    targetLabel: string
  }>(),
  {
    wordId: null,
    senseId: null,
    exampleId: null,
  },
)

const emit = defineEmits<{
  submitted: [report: ContentReport]
}>()

const reason = ref<ReportReason>("INACCURATE")
const details = ref("")
const isSubmitting = ref(false)
const submitError = ref<string | null>(null)
const isSubmitted = ref(false)

const trimmedDetailsLength = computed(() => details.value.trim().length)
const canSubmit = computed(() => trimmedDetailsLength.value >= 10 && !isSubmitting.value)

const targetTypeLabel = computed(() => {
  switch (props.targetType) {
    case "WORD":
      return "Word"
    case "SENSE":
      return "Sense"
    case "EXAMPLE":
      return "Example"
  }
})

function resetState() {
  reason.value = "INACCURATE"
  details.value = ""
  isSubmitting.value = false
  submitError.value = null
  isSubmitted.value = false
}

watch(
  () => [open.value, props.targetType, props.wordId, props.senseId, props.exampleId] as const,
  ([isOpen]) => {
    if (isOpen) {
      resetState()
    }
  },
  { immediate: true },
)

async function handleSubmit() {
  if (isSubmitting.value) return
  const trimmedDetails = details.value.trim()
  if (trimmedDetails.length < 10) {
    submitError.value = "Please provide at least 10 characters explaining the issue."
    return
  }

  submitError.value = null
  isSubmitting.value = true
  try {
    const report = await api.curation.createReport({
      target_type: props.targetType,
      id_word: props.wordId ?? null,
      id_sense: props.senseId ?? null,
      id_example: props.exampleId ?? null,
      reason: reason.value,
      details: trimmedDetails,
    })
    isSubmitted.value = true
    emit("submitted", report)
  } catch (err) {
    submitError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to submit your report. Please try again."
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <AppDialog
    v-model:open="open"
    title="Report Content"
    description="Flag inaccurate, unmarked offensive, duplicate, or spam dictionary content for moderator review."
    size="md"
  >
    <div class="flex flex-col gap-5">
      <div class="border border-light bg-ground p-4 flex flex-col gap-2">
        <div class="flex items-center gap-2">
          <span class="badge-side">{{ targetTypeLabel }}</span>
        </div>
        <p class="text-sm font-bold text-main break-words">
          {{ targetLabel }}
        </p>
      </div>

      <div v-if="isSubmitted" class="border border-main bg-white p-5 flex flex-col gap-4">
        <div class="flex items-start gap-3">
          <Check class="size-5 text-main shrink-0 mt-0.5" />
          <div class="flex flex-col gap-1">
            <p class="text-sm font-bold text-main">Report submitted</p>
            <p class="text-sm text-side">
              Thank you for helping keep the lexicon accurate. Our moderation team will review your report.
            </p>
          </div>
        </div>
        <div class="flex justify-end pt-2 border-t border-light">
          <button type="button" class="button-main button--small cursor-pointer" @click="open = false">
            Done
          </button>
        </div>
      </div>

      <form v-else class="flex flex-col gap-5" novalidate @submit.prevent="handleSubmit">
        <div class="flex flex-col gap-2">
          <span class="text-sm font-bold text-main">Reason</span>
          <fieldset class="border-0 p-0 m-0 flex flex-col gap-2">
            <legend class="sr-only">Report reason</legend>
            <label
              v-for="option in REPORT_REASONS"
              :key="option.value"
              class="w-full text-left border px-4 py-3 flex flex-col gap-0.5 cursor-pointer"
              :class="
                reason === option.value
                  ? 'border-main bg-main text-white'
                  : 'border-light bg-white text-main'
              "
            >
              <input
                v-model="reason"
                type="radio"
                name="report-reason"
                :value="option.value"
                :disabled="isSubmitting"
                class="sr-only"
              />
              <span class="text-sm font-bold">{{ option.label }}</span>
              <span
                class="text-xs"
                :class="reason === option.value ? 'text-white/80' : 'text-dull'"
              >
                {{ option.description }}
              </span>
            </label>
          </fieldset>
        </div>

        <FormField
          field-id="report-details"
          label="Details"
          hint="Minimum 10 characters. Describe what needs to be corrected or reviewed."
        >
          <template #action>
            <span class="text-xs text-dull tabular-nums">
              {{ trimmedDetailsLength }}/10 min
            </span>
          </template>
          <textarea
            id="report-details"
            v-model="details"
            rows="3"
            aria-label="Details"
            class="field !h-auto min-h-24 py-3 w-full bg-white text-main resize-none auto-grow-textarea"
            placeholder="Explain the inaccuracy, missing taboo label, or duplicate entry..."
            :disabled="isSubmitting"
          />
        </FormField>

        <div
          v-if="submitError"
          role="alert"
          class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
        >
          {{ submitError }}
        </div>

        <div class="flex items-center justify-end gap-3 pt-2 border-t border-light">
          <button
            type="button"
            class="button-side button--small cursor-pointer"
            :disabled="isSubmitting"
            @click="open = false"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="button-main button--small cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            :disabled="!canSubmit"
          >
            {{ isSubmitting ? "Submitting..." : "Submit Report" }}
          </button>
        </div>
      </form>
    </div>
  </AppDialog>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
