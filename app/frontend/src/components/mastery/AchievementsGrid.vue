<script setup lang="ts">
import { computed, ref } from "vue"
import { Award, Compass, Flame, Trophy } from "lucide-vue-next"
import type { AchievementMilestone, AchievementStatus } from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{
  achievements: AchievementStatus[]
}>()

const emit = defineEmits<{
  inspect: [achievement: AchievementStatus]
}>()

const activeCategory = ref<string>("")

const CATEGORY_TABS = [
  { value: "", label: "All" },
  { value: "STREAK", label: "Streak" },
  { value: "MASTERY", label: "Mastery" },
  { value: "DIALECT_EXPLORER", label: "Dialect Explorer" },
  { value: "COMPETITION", label: "Competition" },
] as const

const TIER_LABELS: Record<string, string> = {
  BRONZE: "Bronze",
  SILVER: "Silver",
  GOLD: "Gold",
  PLATINUM: "Platinum",
  DIAMOND: "Diamond",
}

const filteredAchievements = computed(() => {
  if (!activeCategory.value) return props.achievements
  return props.achievements.filter(
    (item) => item.category.toUpperCase() === activeCategory.value,
  )
})

function categoryIcon(category: string) {
  switch (category.toUpperCase()) {
    case "STREAK":
      return Flame
    case "DIALECT_EXPLORER":
      return Compass
    case "COMPETITION":
    case "ARENA":
      return Trophy
    default:
      return Award
  }
}

function tierLabel(achievement: AchievementStatus): string {
  if (!achievement.is_unlocked) return "Locked"
  const key = achievement.tier?.toUpperCase() ?? ""
  return TIER_LABELS[key] ?? (achievement.tier || "Unlocked")
}

function tierBadgeClass(achievement: AchievementStatus): string {
  if (
    achievement.is_unlocked &&
    ["GOLD", "PLATINUM", "DIAMOND"].includes(achievement.tier?.toUpperCase() ?? "")
  ) {
    return "badge-main"
  }
  return "badge-side"
}

function nextMilestoneFor(achievement: AchievementStatus): AchievementMilestone | null {
  return achievement.milestones?.find((m) => !m.is_reached) ?? null
}

function progressPercent(achievement: AchievementStatus): number {
  const next = nextMilestoneFor(achievement)
  if (!next) {
    return (achievement.milestones?.length ?? 0) > 0 || achievement.is_unlocked ? 100 : 0
  }
  if (next.target <= 0) return 0
  return Math.min(100, Math.round((achievement.progress_current / next.target) * 100))
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <div role="tablist" aria-label="Filter achievements by category" class="flex flex-wrap items-center gap-2">
      <button
        v-for="tab in CATEGORY_TABS"
        :key="tab.value || 'ALL'"
        type="button"
        role="tab"
        :aria-selected="activeCategory === tab.value"
        :class="[
          'button--small cursor-pointer',
          activeCategory === tab.value ? 'button-main' : 'button-side',
        ]"
        @click="activeCategory = tab.value"
      >
        {{ tab.label }}
      </button>
    </div>

    <div
      v-if="filteredAchievements.length === 0"
      class="border border-light bg-white p-6 text-sm text-side"
    >
      No achievements in this category yet.
    </div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <button
        v-for="achievement in filteredAchievements"
        :key="achievement.id_achievement"
        type="button"
        class="border border-light hover:border-main bg-white p-5 text-left flex flex-col justify-between gap-4 cursor-pointer"
        @click="emit('inspect', achievement)"
      >
        <div class="flex flex-col gap-3">
          <div class="flex items-center justify-between gap-2">
            <div
              class="w-9 h-9 border flex items-center justify-center shrink-0"
              :class="
                achievement.is_unlocked
                  ? 'border-main bg-main text-white'
                  : 'border-light bg-ground text-dull'
              "
            >
              <component :is="categoryIcon(achievement.category)" class="size-4" />
            </div>
            <div class="flex items-center gap-2">
              <span
                v-if="achievement.is_unlocked && achievement.times_earned > 0"
                class="text-xs font-bold text-dull tabular-nums"
              >
                {{ achievement.times_earned }}×
              </span>
              <span :class="tierBadgeClass(achievement)">
                {{ tierLabel(achievement) }}
              </span>
            </div>
          </div>

          <div class="flex flex-col gap-1">
            <h3 class="text-base font-black text-main tracking-tight">{{ achievement.name }}</h3>
            <p class="text-sm text-side leading-relaxed">{{ achievement.description }}</p>
          </div>
        </div>

        <div class="flex flex-col gap-2 pt-2 border-t border-light">
          <div class="w-full h-1.5 bg-light overflow-hidden">
            <div class="h-full bg-main" :style="{ width: `${progressPercent(achievement)}%` }" />
          </div>
          <div class="flex items-center justify-between gap-2 text-xs tabular-nums">
            <span v-if="nextMilestoneFor(achievement)" class="text-dull">
              {{ achievement.progress_current }} / {{ nextMilestoneFor(achievement)!.target }}
            </span>
            <span v-else class="text-main font-bold">Max tier reached</span>
            <span class="font-bold text-main">Inspect milestones →</span>
          </div>
        </div>
      </button>
    </div>
  </div>
</template>
