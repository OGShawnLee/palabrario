<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import { RouterLink } from "vue-router"
import { api } from "@/api"
import AchievementDetailDialog from "@/components/mastery/AchievementDetailDialog.vue"
import AchievementsGrid from "@/components/mastery/AchievementsGrid.vue"
import MasteryItemsTable from "@/components/mastery/MasteryItemsTable.vue"
import XPLedgerList from "@/components/mastery/XPLedgerList.vue"
import {
  MasteryStage,
  type AchievementStatus,
  type MasteryDashboard,
  type StudyCardItem,
  type XPTransactionItem,
} from "@bindings/palabrario/pkg/models/index.js"

const dashboard = ref<MasteryDashboard | null>(null)
const masteryItems = ref<StudyCardItem[]>([])
const xpTransactions = ref<XPTransactionItem[]>([])

const activeStage = ref<string>("")
const isLoading = ref(true)
const isItemsLoading = ref(false)
const loadError = ref<string | null>(null)

const isAchievementOpen = ref(false)
const selectedAchievement = ref<AchievementStatus | null>(null)

let latestItemsRequest = 0

async function loadAll() {
  isLoading.value = true
  loadError.value = null
  try {
    const stageParam = activeStage.value ? (activeStage.value as MasteryStage) : undefined
    const [dash, items, ledger] = await Promise.all([
      api.mastery.getMasteryDashboard(),
      api.mastery.listMasteryItems(stageParam),
      api.mastery.listXPLedger(50),
    ])
    dashboard.value = dash
    masteryItems.value = items ?? []
    xpTransactions.value = ledger ?? []
  } catch (error) {
    loadError.value =
      error instanceof Error && error.message
        ? error.message
        : "Unable to load Mastery & XP Ledger. Please try again."
  } finally {
    isLoading.value = false
  }
}

async function handleSelectStage(stage: string) {
  if (activeStage.value === stage && !isItemsLoading.value) return
  activeStage.value = stage
  const requestId = ++latestItemsRequest
  isItemsLoading.value = true
  try {
    const stageParam = stage ? (stage as MasteryStage) : undefined
    const items = await api.mastery.listMasteryItems(stageParam)
    if (requestId === latestItemsRequest) {
      masteryItems.value = items ?? []
    }
  } catch {
    if (requestId === latestItemsRequest) {
      masteryItems.value = []
    }
  } finally {
    if (requestId === latestItemsRequest) {
      isItemsLoading.value = false
    }
  }
}

function handleInspectAchievement(achievement: AchievementStatus) {
  selectedAchievement.value = achievement
  isAchievementOpen.value = true
}

const levelXpProgress = computed(() => (dashboard.value?.total_xp ?? 0) % 1000)
const levelProgressPercent = computed(() => Math.round((levelXpProgress.value / 1000) * 100))

const stageTotal = computed(() => {
  if (!dashboard.value) return 0
  return (
    dashboard.value.count_learning +
    dashboard.value.count_reviewing +
    dashboard.value.count_mastered
  )
})

function stageSharePercent(count: number): number {
  if (stageTotal.value <= 0) return 0
  return Math.round((count / stageTotal.value) * 100)
}

onMounted(() => {
  void loadAll()
})
</script>

<template>
  <main class="flex-1 w-full max-w-6xl mx-auto px-4 pt-10 pb-24 flex flex-col gap-14">
    <header class="border-b border-light pb-8">
      <div class="section-label !mb-2">Personal Workspace</div>
      <h1 class="text-4xl sm:text-5xl font-black text-main tracking-tight">Mastery &amp; XP Ledger</h1>
      <p class="text-base text-side mt-3 max-w-2xl leading-relaxed">
        Track spaced-repetition retention, inspect milestone progress, and audit every experience point earned across Studio and Arena.
      </p>
      <div class="mt-6 flex flex-wrap items-center gap-3 text-sm font-medium">
        <RouterLink to="/studio/study" class="button-main button--small">
          Start Study Round →
        </RouterLink>
        <RouterLink to="/studio" class="button-side button--small">
          ← Back to Studio
        </RouterLink>
      </div>
    </header>

    <div v-if="isLoading" class="border border-light bg-ground p-8 text-sm text-dull">
      Loading Mastery &amp; XP Ledger...
    </div>

    <div
      v-else-if="loadError"
      role="alert"
      class="border border-main bg-white p-8 text-sm text-main flex flex-col items-start gap-3"
    >
      <span>{{ loadError }}</span>
      <button type="button" class="button-main button--small cursor-pointer" @click="loadAll">
        Retry
      </button>
    </div>

    <template v-else-if="dashboard">
      <!-- KPI Strip & Level Progress -->
      <section aria-label="Mastery overview" class="flex flex-col gap-4">
        <div class="grid grid-cols-2 lg:grid-cols-4 divide-y sm:divide-y-0 sm:divide-x divide-light border border-light bg-white">
          <div class="p-5 flex flex-col gap-1">
            <span class="text-xs font-bold text-dull">Words Studied</span>
            <span class="text-2xl sm:text-3xl font-black text-main tabular-nums">
              {{ dashboard.total_words_studied }}
            </span>
          </div>
          <div class="p-5 flex flex-col gap-1">
            <span class="text-xs font-bold text-dull">Due Today</span>
            <span class="text-2xl sm:text-3xl font-black text-main tabular-nums">
              {{ dashboard.due_today_count }}
            </span>
          </div>
          <div class="p-5 flex flex-col gap-1">
            <span class="text-xs font-bold text-dull">Global Retention %</span>
            <span class="text-2xl sm:text-3xl font-black text-main tabular-nums">
              {{ Math.round(dashboard.global_retention) }}%
            </span>
          </div>
          <div class="p-5 flex flex-col gap-1">
            <span class="text-xs font-bold text-dull">Daily Streak</span>
            <div class="flex items-baseline gap-2 tabular-nums">
              <span class="text-2xl sm:text-3xl font-black text-main">
                {{ dashboard.current_streak }}d
              </span>
              <span class="text-xs text-dull">
                Best {{ dashboard.longest_streak }}d
              </span>
            </div>
          </div>
        </div>

        <div class="border border-light bg-white p-5 flex flex-col gap-3">
          <div class="flex flex-wrap items-center justify-between gap-2 text-sm tabular-nums">
            <div class="flex items-center gap-2">
              <span class="font-black text-main">Level {{ dashboard.current_level }}</span>
              <span class="text-dull">·</span>
              <span class="text-side font-medium">{{ dashboard.total_xp }} total XP</span>
            </div>
            <span class="text-xs font-bold text-dull">
              {{ levelXpProgress }} / 1000 XP to Level {{ dashboard.current_level + 1 }}
            </span>
          </div>
          <div class="w-full h-2 bg-light overflow-hidden">
            <div class="h-full bg-main" :style="{ width: `${levelProgressPercent}%` }" />
          </div>
        </div>

        <!-- Segmented Stage Distribution -->
        <div class="border border-light bg-white p-5 flex flex-col gap-3">
          <div class="flex flex-wrap items-center justify-between gap-3 text-xs tabular-nums">
            <span class="font-bold text-dull">Stage distribution</span>
            <div class="flex flex-wrap items-center gap-4 font-bold text-main">
              <span>Learning: {{ dashboard.count_learning }}</span>
              <span>Reviewing: {{ dashboard.count_reviewing }}</span>
              <span>Mastered: {{ dashboard.count_mastered }}</span>
            </div>
          </div>
          <div class="w-full h-2.5 bg-light flex overflow-hidden">
            <div
              v-if="dashboard.count_mastered > 0"
              class="h-full bg-main"
              :style="{ width: `${stageSharePercent(dashboard.count_mastered)}%` }"
            />
            <div
              v-if="dashboard.count_reviewing > 0"
              class="h-full bg-side"
              :style="{ width: `${stageSharePercent(dashboard.count_reviewing)}%` }"
            />
            <div
              v-if="dashboard.count_learning > 0"
              class="h-full bg-dull"
              :style="{ width: `${stageSharePercent(dashboard.count_learning)}%` }"
            />
          </div>
        </div>
      </section>

      <!-- 01 / Achievements & Milestones -->
      <section class="flex flex-col gap-4">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="section-label !mb-0">01 / Achievements &amp; Milestones</h2>
          <span class="text-xs text-dull tabular-nums">
            {{ dashboard.achievements.filter((a) => a.is_unlocked).length }} / {{ dashboard.achievements.length }} unlocked
          </span>
        </div>
        <AchievementsGrid
          :achievements="dashboard.achievements"
          @inspect="handleInspectAchievement"
        />
      </section>

      <!-- 02 / Vocabulary Mastery Ledger -->
      <section class="flex flex-col gap-4">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="section-label !mb-0">02 / Vocabulary Mastery Ledger</h2>
          <span class="text-xs text-dull tabular-nums">{{ masteryItems.length }} senses</span>
        </div>
        <MasteryItemsTable
          :items="masteryItems"
          :active-stage="activeStage"
          :is-loading="isItemsLoading"
          @select-stage="handleSelectStage"
        />
      </section>

      <!-- 03 / Auditable XP Ledger -->
      <section class="flex flex-col gap-4">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="section-label !mb-0">03 / Auditable XP Ledger</h2>
          <span class="text-xs text-dull tabular-nums">Latest {{ xpTransactions.length }} entries</span>
        </div>
        <XPLedgerList :transactions="xpTransactions" />
      </section>
    </template>

    <AchievementDetailDialog
      v-model:open="isAchievementOpen"
      :achievement="selectedAchievement"
    />
  </main>
</template>
