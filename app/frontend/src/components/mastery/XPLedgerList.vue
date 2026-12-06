<script setup lang="ts">
import type { XPTransactionItem } from "@bindings/palabrario/pkg/models/index.js"

defineProps<{
  transactions: XPTransactionItem[]
}>()

const REASON_LABELS: Record<string, string> = {
  QUIZ_CORRECT: "Study Review",
  MATCH_WIN: "Arena Match Victory",
  DAILY_STREAK: "Daily Streak Bonus",
  DECK_COMPLETED: "Round Completed",
  ACHIEVEMENT_UNLOCKED: "Achievement Milestone",
}

function reasonLabel(reason: string): string {
  return REASON_LABELS[reason.toUpperCase()] ?? reason
}

function formatTimestamp(iso?: string | null): string {
  if (!iso) return "—"
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime()) || parsed.getFullYear() <= 1) return "—"
  return parsed.toLocaleString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
  })
}
</script>

<template>
  <div v-if="transactions.length === 0" class="border border-light bg-white p-6 text-sm text-side">
    No XP transactions recorded yet. Complete a study round or arena match to start your auditable ledger.
  </div>

  <div v-else class="border border-light bg-white divide-y divide-light">
    <div
      v-for="tx in transactions"
      :key="tx.id_transaction"
      class="px-4 py-3.5 sm:px-5 flex flex-wrap items-center justify-between gap-3"
    >
      <div class="flex flex-col gap-0.5 min-w-0">
        <span class="text-sm font-bold text-main">{{ reasonLabel(tx.reason) }}</span>
        <span class="text-xs text-dull tabular-nums">{{ formatTimestamp(tx.created_at) }}</span>
      </div>
      <span class="text-sm font-black text-main tabular-nums shrink-0">
        +{{ tx.amount_xp }} XP
      </span>
    </div>
  </div>
</template>
