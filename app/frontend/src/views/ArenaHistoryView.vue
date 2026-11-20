<script setup lang="ts">
import { onMounted, ref } from "vue"
import { RouterLink } from "vue-router"
import { api } from "@/api"
import MatchReplayDialog from "@/components/arena/MatchReplayDialog.vue"
import type { ArenaParticipant, MatchSummary } from "@bindings/palabrario/pkg/models/index.js"

const matches = ref<MatchSummary[]>([])
const isLoading = ref(true)
const errorMessage = ref("")
const isReplayOpen = ref(false)
const selectedMatchId = ref<string | null>(null)

function getTopPlayer(match: MatchSummary): ArenaParticipant | null {
  if (!match.podium || match.podium.length === 0) return null
  if (match.winner_user_id) {
    const winner = match.podium.find((player) => player.id_user === match.winner_user_id)
    if (winner) return winner
  }
  return [...match.podium].sort((a, b) => a.rank - b.rank)[0] ?? null
}

function formatFinishedAt(value: string): string {
  if (!value) return "—"
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date)
}

async function fetchHistory() {
  isLoading.value = true
  errorMessage.value = ""
  try {
    matches.value = (await api.arena.listMatchHistory(20)) ?? []
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : "Could not load match history."
  } finally {
    isLoading.value = false
  }
}

function openReplay(matchId: string) {
  selectedMatchId.value = matchId
  isReplayOpen.value = true
}

onMounted(fetchHistory)
</script>

<template>
  <main class="flex-1 w-full max-w-6xl mx-auto px-4 pt-10 pb-20">
    <div class="mb-6">
      <RouterLink to="/arena" class="text-sm font-medium text-side underline">
        ← Back to Arena
      </RouterLink>
    </div>

    <h1 class="text-3xl sm:text-4xl font-black text-main tracking-tight mb-8">
      Match History &amp; Replays
    </h1>

    <div v-if="isLoading" class="border border-light bg-white p-6 text-sm text-dull">
      Loading match history...
    </div>

    <div
      v-else-if="errorMessage"
      class="border border-main bg-white p-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
      role="alert"
    >
      <p class="text-sm text-main">{{ errorMessage }}</p>
      <button type="button" class="button-side button--small cursor-pointer" @click="fetchHistory">
        Retry
      </button>
    </div>

    <div v-else-if="matches.length === 0" class="border border-light bg-white p-8 text-center">
      <p class="font-bold text-main">No matches played yet</p>
      <p class="text-sm text-side mt-1 mb-6">
        Join an open room or start a private match to build your replay archive.
      </p>
      <RouterLink to="/arena" class="button-main">
        Explore Open Matches →
      </RouterLink>
    </div>

    <div v-else class="border border-light divide-y divide-light bg-white">
      <div
        class="hidden sm:grid grid-cols-[6.5rem_1fr_9rem_11rem_8.5rem_8.5rem] gap-4 px-4 h-10 items-center bg-ground text-xs font-bold text-dull"
      >
        <span>Room</span>
        <span>Deck</span>
        <span>Format</span>
        <span>Top Score</span>
        <span>Finished</span>
        <span />
      </div>

      <div
        v-for="match in matches"
        :key="match.id_match"
        class="flex flex-col gap-2 px-4 py-3 sm:grid sm:grid-cols-[6.5rem_1fr_9rem_11rem_8.5rem_8.5rem] sm:gap-4 sm:items-center"
      >
        <div class="flex items-center justify-between sm:contents">
          <span class="font-bold text-main">#{{ match.room_code }}</span>
          <span class="sm:hidden text-xs text-dull tabular-nums">
            {{ formatFinishedAt(match.finished_at) }}
          </span>
        </div>

        <p class="font-medium text-main truncate">{{ match.deck_title }}</p>

        <span class="text-sm text-side tabular-nums">
          {{ match.total_rounds }} rounds · {{ match.round_time_sec }}s
        </span>

        <div class="text-sm text-side min-w-0 truncate">
          <template v-if="getTopPlayer(match)">
            <span class="font-medium text-main">@{{ getTopPlayer(match)!.user_name }}</span>
            <span class="text-dull tabular-nums">
              · {{ getTopPlayer(match)!.score.toLocaleString() }} pts
            </span>
          </template>
          <span v-else class="text-dull">—</span>
        </div>

        <span class="hidden sm:block text-xs text-dull tabular-nums">
          {{ formatFinishedAt(match.finished_at) }}
        </span>

        <button
          type="button"
          class="button-side--light button--small cursor-pointer"
          @click="openReplay(match.id_match)"
        >
          View Replay →
        </button>
      </div>
    </div>

    <MatchReplayDialog v-model:open="isReplayOpen" :match-id="selectedMatchId" />
  </main>
</template>
