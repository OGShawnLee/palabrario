<script setup lang="ts">
import { computed } from "vue"
import { Award, Compass, Flame, Trophy } from "lucide-vue-next"
import AppDialog from "@/components/ui/AppDialog.vue"
import type { AchievementMilestone, AchievementStatus } from "@bindings/palabrario/pkg/models/index.js"

const open = defineModel<boolean>("open", { default: false })

const props = defineProps<{
  achievement: AchievementStatus | null
}>()

const CATEGORY_LABELS: Record<string, string> = {
  STREAK: "Streak",
  MASTERY: "Mastery",
  DIALECT_EXPLORER: "Dialect Explorer",
  COMPETITION: "Competition",
}

const TIER_LABELS: Record<string, string> = {
  BRONZE: "Bronze",
  SILVER: "Silver",
  GOLD: "Gold",
  PLATINUM: "Platinum",
  DIAMOND: "Diamond",
}

const categoryLabel = computed(() => {
  const cat = props.achievement?.category?.toUpperCase() ?? ""
  return CATEGORY_LABELS[cat] ?? (props.achievement?.category || "Achievement")
})

const categoryIcon = computed(() => {
  switch (props.achievement?.category?.toUpperCase()) {
    case "STREAK":
      return Flame
    case "DIALECT_EXPLORER":
      return Compass
    case "COMPETITION":
      return Trophy
    default:
      return Award
  }
})

const tierLabel = computed(() => {
  const tier = props.achievement?.tier?.toUpperCase() ?? ""
  return TIER_LABELS[tier] ?? (props.achievement?.tier || "Locked")
})

const milestones = computed(() => props.achievement?.milestones ?? [])

const nextMilestone = computed<AchievementMilestone | null>(() => {
  return milestones.value.find((m) => !m.is_reached) ?? null
})

const progressPercent = computed(() => {
  if (!props.achievement) return 0
  if (!nextMilestone.value) return milestones.value.length > 0 ? 100 : 0
  if (nextMilestone.value.target <= 0) return 0
  return Math.min(100, Math.round((props.achievement.progress_current / nextMilestone.value.target) * 100))
})

function formatTier(tier: string): string {
  return TIER_LABELS[tier.toUpperCase()] ?? tier
}

function formatTarget(target: number): string {
  if (props.achievement?.code === "daily_streak") {
    return `${target}d`
  }
  return `${target}×`
}

function formatDate(value?: string | null): string {
  if (!value) return "Not yet earned"
  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime()) || parsed.getFullYear() <= 1) {
    return "Not yet earned"
  }
  return parsed.toLocaleDateString("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  })
}
</script>

<template>
  <AppDialog v-model:open="open" size="lg" title="Achievement Dossier">
    <div v-if="achievement" class="flex flex-col gap-6">
      <!-- Monochrome Swiss Hero Band -->
      <section class="bg-main text-white p-6 border border-main flex flex-col sm:flex-row sm:items-center gap-5">
        <div class="w-14 h-14 shrink-0 border border-white/30 bg-white/10 flex items-center justify-center">
          <component :is="categoryIcon" class="size-7 text-white" />
        </div>

        <div class="flex-1 min-w-0 flex flex-col gap-2">
          <div class="text-xs font-bold text-white/75">
            Achievement · {{ categoryLabel }}
          </div>
          <h2 class="text-xl sm:text-2xl font-black tracking-tight text-white">
            {{ achievement.name }}
          </h2>
          <p class="text-sm text-white/85 leading-relaxed">
            {{ achievement.description }}
          </p>
          <div class="flex flex-wrap items-center gap-2 pt-1">
            <span class="badge bg-white text-main border-white">
              {{ tierLabel }}
            </span>
            <span class="badge bg-white/10 text-white border-white/30 tabular-nums">
              +{{ achievement.xp_reward }} XP Bonus
            </span>
          </div>
        </div>
      </section>

      <!-- 3-Column Stats Strip -->
      <section
        aria-label="Achievement statistics"
        class="grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-light border border-light bg-white"
      >
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Times Earned</span>
          <span class="text-xl font-black text-main tabular-nums">
            {{ achievement.is_unlocked ? achievement.times_earned : 0 }}
          </span>
        </div>
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Last Earned</span>
          <span class="text-sm font-bold text-main">
            {{ formatDate(achievement.last_earned_at ?? achievement.unlocked_at) }}
          </span>
        </div>
        <div class="p-4 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">First Earned</span>
          <span class="text-sm font-bold text-main">
            {{ formatDate(achievement.first_earned_at ?? achievement.unlocked_at) }}
          </span>
        </div>
      </section>

      <!-- Stepped Milestone Track -->
      <section v-if="milestones.length > 0" class="border border-light bg-white p-5 flex flex-col gap-5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="section-label !mb-0">Milestones for this achievement</h3>
          <span class="badge-side tabular-nums">
            Current: {{ achievement.progress_current }}
          </span>
        </div>

        <div class="overflow-x-auto pb-1">
          <div class="flex items-start min-w-max">
            <template v-for="(milestone, index) in milestones" :key="`${milestone.tier}-${milestone.target}`">
              <div class="flex flex-col items-center text-center w-24 shrink-0 gap-2">
                <div
                  class="w-11 h-11 border flex items-center justify-center text-xs font-black tabular-nums"
                  :class="
                    milestone.is_reached
                      ? 'bg-main text-white border-main'
                      : 'bg-ground text-dull border-light'
                  "
                >
                  {{ formatTarget(milestone.target) }}
                </div>
                <div class="flex flex-col gap-0.5">
                  <span class="text-xs font-bold text-main">
                    {{ formatTier(milestone.tier) }}
                  </span>
                  <span class="text-xs text-dull tabular-nums">
                    +{{ milestone.xp_bonus }} XP
                  </span>
                </div>
              </div>

              <div
                v-if="index < milestones.length - 1"
                class="h-0.5 w-8 sm:w-12 mt-5 shrink-0"
                :class="milestone.is_reached && milestones[index + 1]?.is_reached ? 'bg-main' : 'bg-light'"
              />
            </template>
          </div>
        </div>

        <!-- Progress toward next milestone -->
        <div class="flex flex-col gap-2 pt-2 border-t border-light">
          <div class="w-full h-2 bg-light overflow-hidden">
            <div class="h-full bg-main" :style="{ width: `${progressPercent}%` }" />
          </div>
          <p v-if="nextMilestone" class="text-xs font-medium text-side tabular-nums">
            {{ achievement.progress_current }} / {{ nextMilestone.target }} toward
            {{ formatTier(nextMilestone.tier) }} (+{{ nextMilestone.xp_bonus }} XP)
          </p>
          <p v-else class="text-xs font-bold text-main">
            All milestones completed
          </p>
        </div>
      </section>
    </div>
  </AppDialog>
</template>
