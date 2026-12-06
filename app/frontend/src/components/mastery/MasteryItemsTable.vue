<script setup lang="ts">
import { RouterLink } from "vue-router"
import type { StudyCardItem } from "@bindings/palabrario/pkg/models/index.js"

defineProps<{
  items: StudyCardItem[]
  activeStage: string
  isLoading: boolean
}>()

const emit = defineEmits<{
  selectStage: [stage: string]
}>()

const STAGE_TABS = [
  { value: "", label: "All" },
  { value: "LEARNING", label: "Learning" },
  { value: "REVIEWING", label: "Reviewing" },
  { value: "MASTERED", label: "Mastered" },
] as const

const STAGE_LABELS: Record<string, string> = {
  NEW: "New",
  LEARNING: "Learning",
  REVIEWING: "Reviewing",
  MASTERED: "Mastered",
}

function stageLabel(stage?: string): string {
  if (!stage) return "New"
  return STAGE_LABELS[stage.toUpperCase()] ?? stage
}

function stageBadgeClass(stage?: string): string {
  return stage?.toUpperCase() === "MASTERED" ? "badge-main" : "badge-side"
}

function masteryPercent(item: StudyCardItem): number {
  const raw = item.current_mastery?.mastery_percentage ?? 0
  return Math.max(0, Math.min(100, Math.round(raw)))
}

function easinessLabel(item: StudyCardItem): string {
  const ef = item.current_mastery?.easiness_factor ?? 2.5
  return ef.toFixed(2)
}

function intervalLabel(item: StudyCardItem): string {
  const days = item.current_mastery?.current_interval_days ?? 0
  return days === 1 ? "1 day" : `${days} days`
}

function nextReviewLabel(item: StudyCardItem): string {
  const raw = item.current_mastery?.next_review_at
  if (!raw) return "Due now"
  const parsed = new Date(raw)
  if (Number.isNaN(parsed.getTime()) || parsed.getFullYear() <= 1) return "Due now"
  if (parsed.getTime() <= Date.now()) return "Due now"
  return parsed.toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
  })
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <div role="tablist" aria-label="Filter vocabulary by mastery stage" class="flex flex-wrap items-center gap-2">
      <button
        v-for="tab in STAGE_TABS"
        :key="tab.value || 'ALL'"
        type="button"
        role="tab"
        :aria-selected="activeStage === tab.value"
        :class="[
          'button--small cursor-pointer',
          activeStage === tab.value ? 'button-main' : 'button-side',
        ]"
        @click="emit('selectStage', tab.value)"
      >
        {{ tab.label }}
      </button>
    </div>

    <div v-if="isLoading" class="border border-light bg-ground p-6 text-sm text-dull">
      Loading vocabulary mastery ledger...
    </div>

    <div v-else-if="items.length === 0" class="border border-light bg-white p-6 text-sm text-side">
      No studied senses match this stage yet. Complete a study round to record SM-2 progress here.
    </div>

    <div v-else class="border border-light bg-white divide-y divide-light">
      <article
        v-for="item in items"
        :key="item.id_sense"
        class="p-4 sm:p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
      >
        <div class="flex flex-col gap-1.5 min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <RouterLink
              :to="`/dictionary/word/${item.id_word}`"
              class="text-base font-black text-main hover:underline"
            >
              {{ item.lemma }}
            </RouterLink>
            <span v-if="item.region_name" class="badge-side">{{ item.region_name }}</span>
            <span :class="stageBadgeClass(item.current_mastery?.progress_stage)">
              {{ stageLabel(item.current_mastery?.progress_stage) }}
            </span>
          </div>
          <p class="text-sm text-side leading-relaxed">{{ item.short_definition }}</p>
        </div>

        <div class="flex flex-col sm:flex-row sm:items-center gap-4 lg:gap-6 shrink-0">
          <div class="w-full sm:w-36 flex flex-col gap-1.5">
            <div class="flex items-center justify-between text-xs tabular-nums">
              <span class="text-dull font-medium">Mastery</span>
              <span class="font-bold text-main">{{ masteryPercent(item) }}%</span>
            </div>
            <div class="w-full h-1.5 bg-light overflow-hidden">
              <div class="h-full bg-main" :style="{ width: `${masteryPercent(item)}%` }" />
            </div>
          </div>

          <div class="grid grid-cols-3 gap-4 text-xs tabular-nums min-w-60">
            <div class="flex flex-col gap-0.5">
              <span class="text-dull font-medium">Interval</span>
              <span class="font-bold text-main">{{ intervalLabel(item) }}</span>
            </div>
            <div class="flex flex-col gap-0.5">
              <span class="text-dull font-medium">SM-2 EF</span>
              <span class="font-bold text-main">{{ easinessLabel(item) }}</span>
            </div>
            <div class="flex flex-col gap-0.5">
              <span class="text-dull font-medium">Next review</span>
              <span class="font-bold text-main">{{ nextReviewLabel(item) }}</span>
            </div>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>
