<script setup lang="ts">
import { computed, ref } from "vue"
import { Award, Compass, Flame, Trophy } from "lucide-vue-next"
import AchievementDetailDialog from "@/components/mastery/AchievementDetailDialog.vue"
import type { AchievementStatus } from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{ badges: AchievementStatus[] }>()

const achieved = computed(() => props.badges.filter((badge) => badge.is_unlocked))
const isDialogOpen = ref(false)
const selectedAchievement = ref<AchievementStatus | null>(null)

function inspectBadge(badge: AchievementStatus) {
  selectedAchievement.value = badge
  isDialogOpen.value = true
}

// Temporary monochrome tier treatment; see PROGRESS.md "Medal coloring".
function tierLabel(tier: string): string {
  const lower = tier.toLowerCase()
  return lower.charAt(0).toUpperCase() + lower.slice(1)
}

function tierClass(tier: string): string {
  return ["GOLD", "PLATINUM", "DIAMOND"].includes(tier.toUpperCase()) ? "badge-main" : "badge-side"
}

function categoryIcon(category: string) {
  const key = category.toUpperCase()
  if (key === "STREAK") return Flame
  if (key === "COMPETITION" || key === "ARENA") return Trophy
  if (key === "DIALECT_EXPLORER") return Compass
  return Award
}

function formatDate(iso?: string | null): string {
  if (!iso) return ""
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" })
}
</script>

<template>
  <section>
    <div class="flex items-baseline justify-between gap-4 mb-6">
      <div>
        <div class="section-label">02 / Milestones</div>
        <h2 class="text-2xl sm:text-3xl font-bold text-main tracking-tight">Earned, not given.</h2>
      </div>
      <span class="text-xs text-dull tabular-nums">{{ achieved.length }} unlocked</span>
    </div>

    <div v-if="achieved.length === 0" class="border border-light bg-white p-6 text-sm text-dull">
      No achievements unlocked yet.
    </div>
    <div
      v-else
      class="grid grid-cols-1 divide-y divide-light md:grid-cols-3 md:divide-y-0 md:divide-x border-t border-b border-light"
    >
      <button
        v-for="badge in achieved"
        :key="badge.id_achievement"
        type="button"
        class="py-6 md:px-6 md:first:pl-0 md:last:pr-0 flex flex-col justify-between gap-3 text-left hover:bg-white cursor-pointer"
        @click="inspectBadge(badge)"
      >
        <div class="flex items-center justify-between w-full">
          <component :is="categoryIcon(badge.category)" class="w-5 h-5 text-main" />
          <div class="flex items-center gap-2">
            <span v-if="badge.times_earned > 1" class="text-xs font-bold text-dull tabular-nums">
              {{ badge.times_earned }}×
            </span>
            <span :class="tierClass(badge.tier)">{{ tierLabel(badge.tier) }}</span>
          </div>
        </div>
        <div class="flex flex-col gap-1">
          <h3 class="text-lg font-bold text-main">{{ badge.name }}</h3>
          <p class="text-sm text-side">{{ badge.description }}</p>
        </div>
        <span class="text-xs text-dull tabular-nums">
          Unlocked {{ formatDate(badge.unlocked_at) }} · +{{ badge.xp_reward }} XP
        </span>
      </button>
    </div>

    <AchievementDetailDialog
      v-model:open="isDialogOpen"
      :achievement="selectedAchievement"
    />
  </section>
</template>
