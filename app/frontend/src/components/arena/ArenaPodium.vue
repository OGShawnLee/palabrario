<script setup lang="ts">
import { computed, ref } from "vue"
import { RouterLink } from "vue-router"
import MatchReplayDialog from "@/components/arena/MatchReplayDialog.vue"
import { REGIONS } from "@/data/regions"
import type { ArenaParticipant, MatchSummary } from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{
  summary: MatchSummary
  currentUserId: string | null
}>()

const isReplayOpen = ref(false)

const sortedPodium = computed<ArenaParticipant[]>(() =>
  [...(props.summary.podium ?? [])].sort((a, b) => a.rank - b.rank),
)

function formatRank(rank: number): string {
  if (rank === 1) return "1st"
  if (rank === 2) return "2nd"
  if (rank === 3) return "3rd"
  return `${rank}th`
}

function getXpReward(rank: number): string {
  if (rank === 1) return "+150 XP"
  if (rank === 2) return "+100 XP"
  if (rank === 3) return "+75 XP"
  return "+40 XP"
}

function getRegionName(dialectCode?: string | null): string {
  if (!dialectCode) return ""
  const normalized = dialectCode.trim().toUpperCase()
  return REGIONS.find((region) => region.code === normalized)?.name ?? ""
}
</script>

<template>
  <section class="border border-light bg-white p-6 sm:p-8 space-y-8">
    <div class="space-y-2">
      <p class="section-label !mb-0 tabular-nums">
        Final Standings · #{{ summary.room_code }}
      </p>
      <h1 class="text-3xl sm:text-4xl font-black text-main tracking-tight">
        {{ summary.deck_title }}
      </h1>
      <p class="text-sm text-side tabular-nums">
        {{ summary.total_rounds }} rounds · {{ summary.round_time_sec }}s per round
      </p>
    </div>

    <div class="border border-light divide-y divide-light bg-white">
      <div
        v-for="player in sortedPodium"
        :key="player.id_user"
        class="flex flex-col gap-2 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between"
        :class="player.id_user === currentUserId ? 'bg-ground' : 'bg-white'"
      >
        <div class="flex items-center gap-3 min-w-0">
          <span
            class="w-10 text-sm font-black tabular-nums shrink-0"
            :class="player.rank === 1 ? 'text-main' : 'text-dull'"
          >
            {{ formatRank(player.rank) }}
          </span>
          <div class="min-w-0">
            <p class="text-sm font-bold text-main truncate">
              {{ player.name || player.user_name }}
            </p>
            <p class="text-xs text-dull truncate">
              @{{ player.user_name }}
              <span v-if="player.id_user === currentUserId"> (you)</span>
            </p>
          </div>
          <span v-if="getRegionName(player.dialect_code)" class="badge-side shrink-0">
            {{ getRegionName(player.dialect_code) }}
          </span>
        </div>

        <div class="flex items-center gap-3 sm:justify-end shrink-0">
          <span :class="player.rank === 1 ? 'badge-main' : 'badge-side'" class="tabular-nums">
            {{ getXpReward(player.rank) }}
          </span>
          <span class="text-sm font-black text-main tabular-nums min-w-20 text-right">
            {{ player.score.toLocaleString() }} pts
          </span>
        </div>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-4 pt-2 border-t border-light">
      <RouterLink to="/arena" class="button-side--light">
        ← Back to Arena
      </RouterLink>

      <button
        v-if="summary.id_match"
        type="button"
        class="button-main cursor-pointer"
        @click="isReplayOpen = true"
      >
        Inspect Full Replay →
      </button>
    </div>

    <MatchReplayDialog
      v-if="summary.id_match"
      v-model:open="isReplayOpen"
      :match-id="summary.id_match"
    />
  </section>
</template>
