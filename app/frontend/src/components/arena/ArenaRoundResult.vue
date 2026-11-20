<script setup lang="ts">
import { computed } from "vue"
import { Check, Minus } from "lucide-vue-next"
import { REGIONS } from "@/data/regions"
import type { ArenaQuestion, RoundResultPayload } from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{
  question: ArenaQuestion
  roundResult: RoundResultPayload
  selectedOption: string | null
  totalRounds: number
  currentUserId: string | null
}>()

const isImageRound = computed(() => props.question.modality === "WORD_TO_IMAGE")

const isUserCorrect = computed(
  () =>
    props.selectedOption !== null &&
    props.selectedOption.trim() === props.roundResult.correct_option.trim(),
)

const statusMessage = computed(() => {
  if (props.selectedOption === null) return "Time's up — no answer submitted"
  return isUserCorrect.value ? "Correct answer" : "Incorrect answer"
})

function getRegionName(dialectCode?: string | null): string {
  if (!dialectCode) return ""
  const normalized = dialectCode.trim().toUpperCase()
  return REGIONS.find((region) => region.code === normalized)?.name ?? ""
}

function isCorrectOption(option: string): boolean {
  return option.trim() === props.roundResult.correct_option.trim()
}

function isUserChoice(option: string): boolean {
  return props.selectedOption !== null && option.trim() === props.selectedOption.trim()
}
</script>

<template>
  <div class="grid grid-cols-1 lg:grid-cols-[1fr_20rem] gap-6 items-start">
    <section class="border border-light bg-white p-6 sm:p-8 space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span class="text-xs font-bold text-dull tabular-nums">
          Round {{ roundResult.round_number }} / {{ totalRounds }} · Result
        </span>
        <span :class="isUserCorrect ? 'badge-main' : 'badge-side'">
          {{ statusMessage }}
        </span>
      </div>

      <h2 class="text-xl sm:text-2xl font-bold text-main leading-snug">
        {{ question.prompt }}
      </h2>

      <div v-if="isImageRound" class="grid grid-cols-2 gap-3">
        <div
          v-for="(option, index) in question.options"
          :key="index"
          class="border p-2.5 space-y-2 rounded-none"
          :class="
            isCorrectOption(option)
              ? 'border-main bg-ground'
              : isUserChoice(option)
                ? 'border-dull bg-white'
                : 'border-light bg-white opacity-60'
          "
        >
          <img
            :src="option"
            :alt="`Option ${index + 1}`"
            class="w-full aspect-video object-contain bg-ground"
          />
          <div class="flex items-center justify-between gap-2 text-xs">
            <span class="font-medium text-side tabular-nums">Option {{ index + 1 }}</span>
            <span v-if="isCorrectOption(option)" class="inline-flex items-center gap-1 font-bold text-main">
              <Check class="size-3.5" />
              Correct
            </span>
            <span v-else-if="isUserChoice(option)" class="inline-flex items-center gap-1 text-dull">
              <Minus class="size-3.5" />
              Your pick
            </span>
          </div>
        </div>
      </div>

      <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div
          v-for="(option, index) in question.options"
          :key="index"
          class="border px-4 py-3 text-sm flex items-center justify-between gap-2 rounded-none"
          :class="
            isCorrectOption(option)
              ? 'border-main bg-ground font-bold text-main'
              : isUserChoice(option)
                ? 'border-dull bg-white text-main'
                : 'border-light bg-white text-dull'
          "
        >
          <span>{{ option }}</span>
          <span v-if="isCorrectOption(option)" class="inline-flex items-center gap-1 text-xs font-bold text-main shrink-0">
            <Check class="size-4" />
            Correct
          </span>
          <span v-else-if="isUserChoice(option)" class="text-xs text-dull shrink-0">
            Your pick
          </span>
        </div>
      </div>

      <div v-if="roundResult.explanation" class="border border-light bg-ground p-4">
        <p class="section-label !mb-1">Explanation</p>
        <p class="text-sm text-side leading-relaxed">{{ roundResult.explanation }}</p>
      </div>
    </section>

    <aside class="border border-light bg-white">
      <div class="px-4 py-3 border-b border-light bg-ground">
        <h3 class="section-label !mb-0">Leaderboard</h3>
      </div>
      <div class="divide-y divide-light">
        <div
          v-for="player in roundResult.leaderboard"
          :key="player.id_user"
          class="flex items-center justify-between gap-3 px-4 py-3"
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
            {{ player.score.toLocaleString() }} pts
          </span>
        </div>
      </div>
    </aside>
  </div>
</template>
