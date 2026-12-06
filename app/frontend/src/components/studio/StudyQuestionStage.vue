<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Flame, Lightbulb } from "lucide-vue-next"
import type { StudyRoundState } from "@/machines/studyRound.machine"
import type { StudyRoundQuestion } from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{
  question: StudyRoundQuestion
  state: StudyRoundState
  isSubmitting: boolean
}>()

const emit = defineEmits<{
  selectOption: [option: string]
  submitTyped: []
  updateTyped: [value: string]
  useHint: []
  switchToChoices: []
}>()

const MODALITY_LABELS: Record<string, string> = {
  WORD_TO_IMAGE: "Visual Match",
  WORD_TO_DEFINITION: "Meaning Check",
  SENTENCE_COMPLETION: "Context Cloze",
  DEFINITION_TO_WORD: "Word Recall",
  REGIONAL_EQUIVALENT: "Regional Equivalent",
  MASTERY_RECALL: "Mastery Recall",
  TONE_OR_REGISTER: "Tone & Register",
}

const failedImages = ref<Record<number, boolean>>({})

watch(
  () => [props.question.id_sense, props.question.item_order, props.state.inRedemptionPass],
  () => {
    failedImages.value = {}
  },
)

const modalityLabel = computed(
  () => MODALITY_LABELS[props.question.modality] ?? props.question.modality,
)

const modeBadgeLabel = computed(() =>
  props.state.mode === "PRACTICE" ? "Practice Mode" : "Due Review",
)

const masteryStageLabel = computed(
  () => props.question.card.current_mastery?.progress_stage || "NEW",
)

const isTypedMode = computed(
  () => props.question.accepts_typed_input && !props.state.preferChoicesOverTyped,
)

const isImageMode = computed(() => props.question.modality === "WORD_TO_IMAGE")

const promptSegments = computed(() => {
  if (props.question.modality !== "SENTENCE_COMPLETION") {
    return null
  }
  const parts = props.question.prompt.split(/_{3,}/)
  return parts.length > 1 ? parts : null
})

function segmentStatus(index: number): "active" | "upcoming" | "missed" | "correct" {
  if (!props.state.inRedemptionPass && index === props.state.currentIndex) {
    return "active"
  }
  if (!props.state.inRedemptionPass && index > props.state.currentIndex) {
    return "upcoming"
  }
  const q = props.state.questions[index]
  if (
    q &&
    props.state.redemptionQueue.some(
      (missed) => missed.id_sense === q.id_sense && missed.item_order === q.item_order,
    )
  ) {
    return "missed"
  }
  return "correct"
}

function segmentClass(index: number): string {
  const status = segmentStatus(index)
  if (status === "correct") return "bg-main text-white border-main"
  if (status === "missed") return "bg-ground border-main text-main line-through"
  if (status === "active") return "border-2 border-main bg-white text-main font-bold"
  return "border-light bg-white text-dull"
}

function handleTypedInput(event: Event) {
  const target = event.target as HTMLInputElement
  emit("updateTyped", target.value)
}

function handleFormSubmit() {
  if (props.isSubmitting || !props.state.typedAnswer.trim()) return
  emit("submitTyped")
}

function onImageError(index: number) {
  failedImages.value = { ...failedImages.value, [index]: true }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <!-- Top Telemetry & Progress Bar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-1.5" aria-label="Round question progress">
        <span
          v-for="(item, idx) in state.questions"
          :key="`${item.id_sense}-${item.item_order}`"
          class="w-7 h-7 border inline-flex items-center justify-center text-xs tabular-nums rounded-none"
          :class="segmentClass(idx)"
        >
          {{ idx + 1 }}
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <span v-if="state.inRedemptionPass" class="badge-main">
          Redemption Pass
        </span>
        <span class="badge-side">{{ modeBadgeLabel }}</span>
        <span
          v-if="state.currentChain >= 2"
          class="badge-main inline-flex items-center gap-1 tabular-nums"
        >
          <Flame class="size-3.5" />
          <span>Chain ×{{ state.currentChain }}</span>
        </span>
      </div>
    </div>

    <!-- Question Surface -->
    <section class="border border-main bg-white p-6 sm:p-8 flex flex-col gap-6 rounded-none">
      <!-- Metadata Row -->
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-light pb-4">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-xs font-bold text-main">{{ modalityLabel }}</span>
          <span v-if="question.card.region_name" class="badge-side">
            {{ question.card.region_name }}
          </span>
          <span v-if="question.card.part_of_speech" class="text-xs text-dull font-medium">
            {{ question.card.part_of_speech }}
          </span>
        </div>
        <span class="badge-side tabular-nums">{{ masteryStageLabel }}</span>
      </div>

      <!-- Prompt Headline -->
      <h2 class="text-xl sm:text-2xl font-bold text-main leading-snug">
        <template v-if="promptSegments">
          <template v-for="(part, idx) in promptSegments" :key="idx">
            <span>{{ part }}</span>
            <span
              v-if="idx < promptSegments.length - 1"
              class="inline-block min-w-20 border-b-2 border-main bg-ground px-2 mx-1 text-center text-dull align-baseline"
            >
              _____
            </span>
          </template>
        </template>
        <template v-else>
          {{ question.prompt }}
        </template>
      </h2>

      <!-- Hint Action & Reveal -->
      <div v-if="question.hint_text" class="flex flex-col items-start gap-2">
        <button
          v-if="!state.hintRevealed"
          type="button"
          class="button-side button--small inline-flex items-center gap-2 cursor-pointer"
          :disabled="isSubmitting"
          @click="emit('useHint')"
        >
          <Lightbulb class="size-4" />
          <span>Show Hint</span>
          <span class="binding">H</span>
        </button>

        <div
          v-else
          class="w-full bg-ground border border-light p-3 text-sm text-side flex flex-col gap-1"
        >
          <span class="text-xs font-bold text-dull">Hint active · Rating capped at Hard</span>
          <span class="text-main font-medium">{{ question.hint_text }}</span>
        </div>
      </div>

      <!-- Answer Area: Image Tiles -->
      <div v-if="isImageMode" class="grid grid-cols-2 gap-3">
        <button
          v-for="(option, index) in question.options"
          :key="index"
          type="button"
          class="relative aspect-video rounded-none border border-light hover:border-main bg-ground overflow-hidden cursor-pointer disabled:opacity-50"
          :disabled="isSubmitting"
          @click="emit('selectOption', option)"
        >
          <img
            v-if="!failedImages[index]"
            :src="option"
            :alt="`Visual option ${index + 1}`"
            class="w-full h-full object-cover"
            @error="onImageError(index)"
          />
          <span v-else class="text-xs text-dull px-2 text-center">
            Image unavailable
          </span>
          <span class="binding absolute bottom-2 right-2 border border-light bg-white">
            {{ index + 1 }}
          </span>
        </button>
      </div>

      <!-- Answer Area: Typed Input -->
      <form
        v-else-if="isTypedMode"
        class="flex flex-col gap-3"
        @submit.prevent="handleFormSubmit"
      >
        <label for="study-typed-answer" class="sr-only">Type your answer</label>
        <input
          id="study-typed-answer"
          type="text"
          class="field w-full bg-white text-main"
          autocomplete="off"
          placeholder="Type your answer..."
          :value="state.typedAnswer"
          :disabled="isSubmitting"
          @input="handleTypedInput"
        />
        <div class="flex flex-wrap items-center gap-3">
          <button
            type="submit"
            class="button-main cursor-pointer"
            :disabled="isSubmitting || !state.typedAnswer.trim()"
          >
            {{ isSubmitting ? "Checking..." : "Submit Answer" }}
          </button>
          <button
            v-if="question.options.length > 0"
            type="button"
            class="button-side cursor-pointer"
            :disabled="isSubmitting"
            @click="emit('switchToChoices')"
          >
            Switch to 4 choices
          </button>
        </div>
      </form>

      <!-- Answer Area: Default 4-Choice Grid -->
      <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <button
          v-for="(option, index) in question.options"
          :key="index"
          type="button"
          class="border border-light hover:border-main bg-white p-4 text-left flex items-center justify-between gap-3 rounded-none cursor-pointer disabled:opacity-50"
          :disabled="isSubmitting"
          @click="emit('selectOption', option)"
        >
          <span class="text-sm sm:text-base font-medium text-main">{{ option }}</span>
          <span class="binding shrink-0">{{ index + 1 }}</span>
        </button>
      </div>
    </section>
  </div>
</template>
