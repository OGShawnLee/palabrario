<script setup lang="ts">
import { computed } from "vue"
import { RouterLink } from "vue-router"
import { Award, Compass, Flame, Trophy } from "lucide-vue-next"
import type {
  AchievementStatus,
  RoundSummaryPayload,
  RoundWordDelta,
} from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{
  summary: RoundSummaryPayload
}>()

const emit = defineEmits<{
  playAgain: [mode: "AUTO" | "PRACTICE"]
  inspectAchievement: [badge: AchievementStatus]
}>()

const headline = computed(() => {
  const acc = props.summary.accuracy_percent
  if (acc >= 100) return "Clean Sweep."
  if (acc >= 80) return "Sharp Session."
  if (acc >= 60) return "Solid Progress."
  return "Keep Building."
})

const modeLabel = computed(() =>
  props.summary.mode === "PRACTICE" ? "Practice Mode" : "Due Review",
)

const avgPaceLabel = computed(() => `${(props.summary.avg_time_ms / 1000).toFixed(1)}s`)

const levelXpProgress = computed(() => props.summary.new_total_xp % 1000)
const levelProgressPercent = computed(() => Math.round((levelXpProgress.value / 1000) * 100))

const hasMissedWords = computed(() =>
  props.summary.word_deltas.some((delta) => !delta.first_try_correct),
)

const closestMilestoneNext = computed(() => {
  const cm = props.summary.closest_milestone
  if (!cm) return null
  return cm.milestones?.find((m) => !m.is_reached) ?? null
})

const closestMilestonePercent = computed(() => {
  const cm = props.summary.closest_milestone
  const next = closestMilestoneNext.value
  if (!cm || !next || next.target <= 0) return 0
  return Math.min(100, Math.round((cm.progress_current / next.target) * 100))
})

function categoryIcon(category: string) {
  switch (category.toUpperCase()) {
    case "STREAK":
      return Flame
    case "DIALECT_EXPLORER":
      return Compass
    case "COMPETITION":
      return Trophy
    default:
      return Award
  }
}

function deltaStatusLabel(delta: RoundWordDelta): string {
  if (delta.first_try_correct) return "First-try"
  if (delta.was_redeemed) return "Redeemed"
  return "Missed"
}
</script>

<template>
  <div class="flex flex-col gap-10">
    <!-- Band 1: Headline, Telemetry & Itemized XP -->
    <section class="border border-main bg-white p-6 sm:p-8 flex flex-col gap-6">
      <div class="flex flex-wrap items-start justify-between gap-4 border-b border-light pb-5">
        <div class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <span class="badge-main">{{ modeLabel }}</span>
            <span v-if="summary.deck_title" class="badge-side">{{ summary.deck_title }}</span>
          </div>
          <h1 class="text-3xl sm:text-5xl font-black text-main tracking-tight">
            {{ headline }}
          </h1>
        </div>
        <div class="text-right tabular-nums">
          <div class="text-xs font-bold text-dull">Round Total</div>
          <div class="text-2xl font-black text-main">+{{ summary.total_xp_earned }} XP</div>
        </div>
      </div>

      <!-- 4 KPI Tiles -->
      <div class="grid grid-cols-2 lg:grid-cols-4 divide-y sm:divide-y-0 sm:divide-x divide-light border border-light bg-ground">
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Accuracy %</span>
          <span class="text-2xl font-black text-main tabular-nums">
            {{ Math.round(summary.accuracy_percent) }}%
          </span>
        </div>
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Best Chain</span>
          <span class="text-2xl font-black text-main tabular-nums">
            ×{{ summary.best_chain }}
          </span>
        </div>
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Avg Pace</span>
          <span class="text-2xl font-black text-main tabular-nums">
            {{ avgPaceLabel }}
          </span>
        </div>
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Daily Streak</span>
          <span class="text-2xl font-black text-main tabular-nums">
            {{ summary.current_streak }}d
          </span>
        </div>
      </div>

      <!-- Itemized XP Breakdown & Level Progress -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <div class="lg:col-span-7 border border-light bg-white divide-y divide-light">
          <div
            v-for="item in summary.xp_breakdown"
            :key="item.reason"
            class="px-4 py-2.5 flex items-center justify-between gap-3 text-sm"
          >
            <span class="text-side">{{ item.label }}</span>
            <span class="font-bold text-main tabular-nums">+{{ item.amount_xp }} XP</span>
          </div>
          <div class="px-4 py-3 bg-ground flex items-center justify-between gap-3 text-sm font-black text-main">
            <span>Total Earned</span>
            <span class="tabular-nums">+{{ summary.total_xp_earned }} XP</span>
          </div>
        </div>

        <div class="lg:col-span-5 border border-light bg-ground p-4 flex flex-col gap-2.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-black text-main tabular-nums">
              Level {{ summary.new_level }}
            </span>
            <span class="text-xs font-bold text-dull tabular-nums">
              {{ levelXpProgress }} / 1000 XP
            </span>
          </div>
          <div class="w-full h-2 bg-light overflow-hidden">
            <div class="h-full bg-main" :style="{ width: `${levelProgressPercent}%` }" />
          </div>
        </div>
      </div>
    </section>

    <!-- Band 2: Round Achievements & Closest Next Milestone -->
    <section class="flex flex-col gap-4">
      <h2 class="section-label !mb-0">Achievements & Milestones</h2>

      <div v-if="summary.round_achievements.length > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <button
          v-for="badge in summary.round_achievements"
          :key="badge.id_achievement"
          type="button"
          class="border border-main bg-white hover:bg-ground p-5 text-left flex items-start justify-between gap-4 cursor-pointer"
          @click="emit('inspectAchievement', badge)"
        >
          <div class="flex items-start gap-3 min-w-0">
            <div class="w-10 h-10 border border-main bg-main text-white flex items-center justify-center shrink-0">
              <component :is="categoryIcon(badge.category)" class="size-5" />
            </div>
            <div class="flex flex-col gap-1 min-w-0">
              <span class="text-sm font-black text-main truncate">{{ badge.name }}</span>
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="badge-side">{{ badge.tier }}</span>
                <span class="text-xs text-dull tabular-nums">{{ badge.times_earned }}×</span>
                <span class="text-xs font-bold text-main tabular-nums">+{{ badge.xp_reward }} XP</span>
              </div>
            </div>
          </div>
          <span class="text-xs font-bold text-main shrink-0">Inspect →</span>
        </button>
      </div>

      <p v-else class="border border-light bg-white p-5 text-sm text-side">
        Keep building chains and mastering senses to unlock milestone bonuses.
      </p>

      <button
        v-if="summary.closest_milestone"
        type="button"
        class="border border-light hover:border-main bg-white p-5 text-left flex flex-col gap-3 cursor-pointer"
        @click="emit('inspectAchievement', summary.closest_milestone)"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="text-xs font-bold text-dull">Closest Next Milestone</span>
            <span class="text-sm font-black text-main">{{ summary.closest_milestone.name }}</span>
          </div>
          <span v-if="closestMilestoneNext" class="text-xs font-bold text-main tabular-nums">
            +{{ closestMilestoneNext.xp_bonus }} XP awaiting
          </span>
        </div>
        <div class="w-full h-1.5 bg-light overflow-hidden">
          <div class="h-full bg-main" :style="{ width: `${closestMilestonePercent}%` }" />
        </div>
        <div class="flex items-center justify-between text-xs text-side tabular-nums">
          <span v-if="closestMilestoneNext">
            {{ summary.closest_milestone.progress_current }} / {{ closestMilestoneNext.target }}
            toward {{ closestMilestoneNext.tier }}
          </span>
          <span class="font-bold text-main">Inspect →</span>
        </div>
      </button>
    </section>

    <!-- Band 3: Mastery Delta Ledger -->
    <section class="flex flex-col gap-4">
      <h2 class="section-label !mb-0">Words in This Round</h2>
      <div class="border border-light bg-white divide-y divide-light">
        <div
          v-for="delta in summary.word_deltas"
          :key="delta.id_sense"
          class="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
        >
          <div class="flex flex-col gap-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <RouterLink
                :to="`/dictionary/word/${delta.id_word}`"
                class="text-base font-black text-main hover:underline"
              >
                {{ delta.lemma }}
              </RouterLink>
              <span v-if="delta.region_name" class="badge-side">{{ delta.region_name }}</span>
              <span class="badge-side">{{ deltaStatusLabel(delta) }}</span>
            </div>
            <p class="text-sm text-side truncate">{{ delta.short_definition }}</p>
          </div>

          <div class="flex flex-col sm:items-end gap-1.5 shrink-0 min-w-52">
            <div class="flex items-center justify-between sm:justify-end gap-3 text-xs tabular-nums">
              <span class="font-bold text-main">
                {{ delta.previous_stage || "NEW" }} {{ delta.previous_mastery_percent }}% →
                {{ delta.updated_stage }} {{ delta.updated_mastery_percent }}%
              </span>
              <span class="text-dull">+{{ delta.next_interval_days }}d</span>
              <span class="font-bold text-main">+{{ delta.xp_awarded }} XP</span>
            </div>
            <div class="w-full h-1.5 bg-light overflow-hidden">
              <div
                class="h-full bg-main"
                :style="{ width: `${Math.max(0, Math.min(100, delta.updated_mastery_percent))}%` }"
              />
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Band 4: Actions -->
    <section class="flex flex-wrap items-center gap-3 border-t border-light pt-6">
      <button type="button" class="button-main cursor-pointer" @click="emit('playAgain', 'AUTO')">
        Play Next Round
      </button>
      <button
        v-if="hasMissedWords"
        type="button"
        class="button-side cursor-pointer"
        @click="emit('playAgain', 'PRACTICE')"
      >
        Drill Missed Words
      </button>
      <RouterLink to="/studio/mastery" class="button-side">
        Open Mastery & XP Ledger
      </RouterLink>
      <RouterLink
        v-if="summary.deck_id"
        :to="`/studio/decks/${summary.deck_id}`"
        class="button-side sm:ml-auto"
      >
        Back to Deck
      </RouterLink>
      <RouterLink v-else to="/studio" class="button-side sm:ml-auto">
        Back to Studio
      </RouterLink>
    </section>
  </div>
</template>
