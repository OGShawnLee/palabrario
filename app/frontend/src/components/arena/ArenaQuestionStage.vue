<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue"
import { REGIONS } from "@/data/regions"
import type { ArenaParticipant, ArenaQuestion } from "@bindings/palabrario/pkg/models/index.js"

const MODALITY_LABELS: Record<string, string> = {
  DEFINITION_TO_WORD: "Definition → Word",
  WORD_TO_DEFINITION: "Word → Definition",
  SENTENCE_COMPLETION: "Sentence completion",
  REGIONAL_EQUIVALENT: "Regional equivalent",
  TONE_OR_REGISTER: "Register & tone",
  WORD_TO_IMAGE: "Word → Image",
}

const props = defineProps<{
  question: ArenaQuestion
  totalRounds: number
  participants: ArenaParticipant[]
  selectedOption: string | null
  isSubmitting?: boolean
  currentUserId: string | null
}>()

const emit = defineEmits<{
  submit: [option: string]
}>()

const remainingMs = ref(0)
const failedImages = ref<Record<number, boolean>>({})
let timerInterval: ReturnType<typeof setInterval> | null = null

const totalMs = computed(() => Math.max(1000, (props.question.time_limit_secs || 15) * 1000))
const remainingSeconds = computed(() => Math.max(0, Math.ceil(remainingMs.value / 1000)))
const progressPercent = computed(() =>
  Math.max(0, Math.min(100, (remainingMs.value / totalMs.value) * 100)),
)
const isLocked = computed(() => props.selectedOption !== null || Boolean(props.isSubmitting))
const isImageRound = computed(() => props.question.modality === "WORD_TO_IMAGE")

const modalityLabel = computed(
  () => MODALITY_LABELS[props.question.modality] ?? props.question.modality,
)

const sortedStandings = computed(() =>
  [...props.participants].sort((a, b) => a.rank - b.rank || b.score - a.score),
)

function getRegionName(dialectCode?: string | null): string {
  if (!dialectCode) return ""
  const normalized = dialectCode.trim().toUpperCase()
  return REGIONS.find((region) => region.code === normalized)?.name ?? ""
}

function clearTimer() {
  if (timerInterval !== null) {
    clearInterval(timerInterval)
    timerInterval = null
  }
}

function startTimer() {
  clearTimer()
  const startedAt = Date.now()
  const duration = totalMs.value
  remainingMs.value = duration

  timerInterval = setInterval(() => {
    const elapsed = Date.now() - startedAt
    const next = Math.max(0, duration - elapsed)
    remainingMs.value = next
    if (next <= 0) {
      clearTimer()
    }
  }, 50)
}

function selectOption(option: string) {
  if (isLocked.value) return
  emit("submit", option)
}

function onImageError(index: number) {
  failedImages.value = { ...failedImages.value, [index]: true }
}

function handleKeydown(event: KeyboardEvent) {
  if (isLocked.value) return
  if (event.ctrlKey || event.metaKey || event.altKey) return
  const target = event.target as HTMLElement | null
  if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.isContentEditable)) {
    return
  }
  const index = Number(event.key) - 1
  if (!Number.isInteger(index) || index < 0 || index > 3) return
  const option = props.question.options[index]
  if (option !== undefined) {
    event.preventDefault()
    selectOption(option)
  }
}

watch(
  () => [props.question.round_number, props.question.time_limit_secs],
  () => {
    failedImages.value = {}
    startTimer()
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener("keydown", handleKeydown)
})

onBeforeUnmount(() => {
  clearTimer()
  window.removeEventListener("keydown", handleKeydown)
})
</script>

<template>
  <div class="grid grid-cols-1 lg:grid-cols-[1fr_18rem] gap-6 items-start">
    <section class="border border-light bg-white p-6 sm:p-8 space-y-6">
      <div class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-2.5">
            <span class="text-xs font-bold text-dull tabular-nums">
              Round {{ question.round_number }} / {{ totalRounds }}
            </span>
            <span class="badge-side">{{ modalityLabel }}</span>
          </div>
          <span class="text-sm font-black text-main tabular-nums">
            {{ remainingSeconds }}s
          </span>
        </div>

        <div class="w-full h-1.5 bg-light overflow-hidden" role="progressbar" :aria-valuenow="remainingSeconds" :aria-valuemax="question.time_limit_secs">
          <div
            class="h-full bg-main transition-[width] duration-75 ease-linear"
            :style="{ width: `${progressPercent}%` }"
          />
        </div>
      </div>

      <h2 class="text-xl sm:text-2xl font-bold text-main leading-snug">
        {{ question.prompt }}
      </h2>

      <div v-if="isImageRound" class="grid grid-cols-2 gap-3">
        <button
          v-for="(option, index) in question.options"
          :key="index"
          type="button"
          class="border p-2.5 text-left flex flex-col gap-2 rounded-none cursor-pointer disabled:cursor-default"
          :class="
            selectedOption === option
              ? 'border-main bg-ground'
              : 'border-light bg-white disabled:opacity-60'
          "
          :disabled="isLocked"
          @click="selectOption(option)"
        >
          <div class="w-full aspect-video bg-ground flex items-center justify-center overflow-hidden">
            <img
              v-if="!failedImages[index]"
              :src="option"
              :alt="`Option ${index + 1}`"
              class="w-full h-full object-contain"
              @error="onImageError(index)"
            />
            <span v-else class="text-xs text-dull px-2 text-center">
              Image unavailable
            </span>
          </div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium text-side tabular-nums">Option {{ index + 1 }}</span>
            <span class="binding">{{ index + 1 }}</span>
          </div>
        </button>
      </div>

      <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <button
          v-for="(option, index) in question.options"
          :key="index"
          type="button"
          class="border px-4 py-3.5 text-left flex items-center justify-between gap-3 rounded-none cursor-pointer disabled:cursor-default"
          :class="
            selectedOption === option
              ? 'border-main bg-main text-white font-bold'
              : 'border-light bg-white text-main disabled:opacity-60'
          "
          :disabled="isLocked"
          @click="selectOption(option)"
        >
          <span class="text-sm sm:text-base">{{ option }}</span>
          <span
            class="binding shrink-0"
            :class="selectedOption === option ? '!bg-white !text-main' : ''"
          >
            {{ index + 1 }}
          </span>
        </button>
      </div>

      <p v-if="selectedOption !== null" class="text-sm font-medium text-side border border-light bg-ground px-4 py-3">
        Answer locked — waiting for players...
      </p>
      <p v-else class="text-xs text-dull">
        Press keys 1–4 or click an option to answer.
      </p>
    </section>

    <aside class="border border-light bg-white">
      <div class="px-4 py-3 border-b border-light bg-ground">
        <h3 class="section-label !mb-0">Standings</h3>
      </div>
      <div class="divide-y divide-light">
        <div
          v-for="player in sortedStandings"
          :key="player.id_user"
          class="flex items-center justify-between gap-3 px-4 py-2.5"
          :class="player.id_user === currentUserId ? 'bg-ground' : 'bg-white'"
        >
          <div class="min-w-0">
            <p class="text-sm font-medium text-main truncate">
              <span class="text-xs font-bold text-dull tabular-nums mr-1.5">{{ player.rank }}.</span>
              @{{ player.user_name }}
            </p>
            <p v-if="getRegionName(player.dialect_code)" class="text-xs text-dull truncate">
              {{ getRegionName(player.dialect_code) }}
            </p>
          </div>
          <span class="text-sm font-bold text-main tabular-nums shrink-0">
            {{ player.score.toLocaleString() }}
          </span>
        </div>
      </div>
    </aside>
  </div>
</template>
