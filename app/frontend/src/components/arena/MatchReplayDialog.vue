<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Check, ChevronLeft, ChevronRight, Minus } from "lucide-vue-next"
import { api } from "@/api"
import AppDialog from "@/components/ui/AppDialog.vue"
import { REGIONS } from "@/data/regions"
import type {
  ArenaParticipant,
  MatchReplayDetail,
  MatchRoundReplay,
  ParticipantRoundAnswer,
} from "@bindings/palabrario/pkg/models/index.js"

const MODALITY_LABELS: Record<string, string> = {
  DEFINITION_TO_WORD: "Definition → Word",
  WORD_TO_DEFINITION: "Word → Definition",
  WORD_TO_IMAGE: "Word → Image",
  SENTENCE_COMPLETION: "Sentence Completion",
  REGIONAL_EQUIVALENT: "Regional Equivalent",
  TONE_OR_REGISTER: "Tone or Register",
}

const open = defineModel<boolean>("open", { default: false })

const props = defineProps<{
  matchId: string | null
  replay?: MatchReplayDetail | null
}>()

const replayData = ref<MatchReplayDetail | null>(null)
const isLoading = ref(false)
const errorMessage = ref("")
const notFound = ref(false)
const selectedRoundIndex = ref(0)

const dialogTitle = computed(() =>
  replayData.value ? `Match #${replayData.value.room_code}` : "Match Replay",
)

const sortedPodium = computed<ArenaParticipant[]>(() => {
  if (!replayData.value?.podium) return []
  return [...replayData.value.podium].sort((a, b) => a.rank - b.rank)
})

const rounds = computed<MatchRoundReplay[]>(() => replayData.value?.rounds ?? [])

const activeRound = computed<MatchRoundReplay | null>(
  () => rounds.value[selectedRoundIndex.value] ?? null,
)

function getRegionName(dialectCode?: string | null): string {
  if (!dialectCode) return ""
  const normalized = dialectCode.trim().toUpperCase()
  return REGIONS.find((region) => region.code === normalized)?.name ?? ""
}

function formatRank(rank: number): string {
  if (rank === 1) return "1st"
  if (rank === 2) return "2nd"
  if (rank === 3) return "3rd"
  return `${rank}th`
}

function formatModality(modality: string): string {
  return MODALITY_LABELS[modality] ?? modality
}

function formatSelectedOption(round: MatchRoundReplay, answer: ParticipantRoundAnswer): string {
  if (!answer.selected_option) return "No answer"
  if (round.modality === "WORD_TO_IMAGE") {
    const idx = round.options.indexOf(answer.selected_option)
    return idx >= 0 ? `Image ${idx + 1}` : "Image"
  }
  return answer.selected_option
}

async function loadReplay() {
  if (!open.value) return

  if (props.replay && (!props.matchId || props.replay.id_match === props.matchId)) {
    replayData.value = props.replay
    errorMessage.value = ""
    notFound.value = false
    isLoading.value = false
    selectedRoundIndex.value = 0
    return
  }

  if (!props.matchId) {
    replayData.value = null
    errorMessage.value = ""
    notFound.value = false
    isLoading.value = false
    return
  }

  isLoading.value = true
  errorMessage.value = ""
  notFound.value = false
  replayData.value = null

  try {
    const detail = await api.arena.getMatchReplay(props.matchId)
    if (!detail) {
      notFound.value = true
      return
    }
    replayData.value = detail
    selectedRoundIndex.value = 0
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : "Could not load match replay."
  } finally {
    isLoading.value = false
  }
}

watch(
  [open, () => props.matchId, () => props.replay],
  () => {
    if (open.value) {
      void loadReplay()
    }
  },
  { immediate: true },
)
</script>

<template>
  <AppDialog
    v-model:open="open"
    :title="dialogTitle"
    description="Match podium standings and round-by-round replay details"
    size="2xl"
  >
    <div v-if="isLoading" class="border border-light bg-ground p-6 text-sm text-dull">
      Loading match replay...
    </div>

    <div
      v-else-if="errorMessage"
      class="border border-main bg-white p-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
      role="alert"
    >
      <p class="text-sm text-main">{{ errorMessage }}</p>
      <button type="button" class="button-side button--small cursor-pointer" @click="loadReplay">
        Retry
      </button>
    </div>

    <div v-else-if="notFound || !replayData" class="border border-light bg-ground p-6 text-sm text-side">
      Match replay not found.
    </div>

    <div v-else class="space-y-6">
      <p class="text-sm text-side tabular-nums">
        #{{ replayData.room_code }} · {{ replayData.deck_title }} ·
        {{ replayData.total_rounds }} rounds · {{ replayData.round_time_sec }}s
      </p>

      <section v-if="sortedPodium.length > 0">
        <h3 class="section-label">Final Podium</h3>
        <div class="border border-light divide-y divide-light bg-white">
          <div
            v-for="player in sortedPodium"
            :key="player.id_user"
            class="flex items-center justify-between gap-4 px-4 py-2.5"
          >
            <div class="flex items-center gap-3 min-w-0">
              <span
                class="w-9 text-xs font-bold tabular-nums"
                :class="player.rank === 1 ? 'text-main' : 'text-dull'"
              >
                {{ formatRank(player.rank) }}
              </span>
              <div class="min-w-0">
                <p class="text-sm font-medium text-main truncate">
                  {{ player.name || player.user_name }}
                </p>
                <p class="text-xs text-dull truncate">@{{ player.user_name }}</p>
              </div>
              <span v-if="getRegionName(player.dialect_code)" class="badge-side shrink-0">
                {{ getRegionName(player.dialect_code) }}
              </span>
            </div>
            <span class="text-sm font-bold text-main tabular-nums shrink-0">
              {{ player.score.toLocaleString() }} pts
            </span>
          </div>
        </div>
      </section>

      <section v-if="rounds.length > 0" class="space-y-4">
        <div class="flex items-center justify-between gap-2 md:hidden">
          <button
            type="button"
            class="button-side button--small cursor-pointer gap-1"
            :disabled="selectedRoundIndex <= 0"
            @click="selectedRoundIndex -= 1"
          >
            <ChevronLeft class="size-4" />
            Previous
          </button>
          <span class="text-xs font-bold text-dull tabular-nums">
            Round {{ selectedRoundIndex + 1 }} of {{ rounds.length }}
          </span>
          <button
            type="button"
            class="button-side button--small cursor-pointer gap-1"
            :disabled="selectedRoundIndex >= rounds.length - 1"
            @click="selectedRoundIndex += 1"
          >
            Next
            <ChevronRight class="size-4" />
          </button>
        </div>

        <div class="md:grid md:grid-cols-[14rem_1fr] md:gap-6 md:items-start">
          <div class="hidden md:flex md:flex-col gap-1.5">
            <h3 class="section-label">Rounds</h3>
            <button
              v-for="(round, index) in rounds"
              :key="round.round_number"
              type="button"
              class="w-full px-3 py-2.5 text-left border text-sm flex items-center gap-2.5 cursor-pointer"
              :class="
                index === selectedRoundIndex
                  ? 'border-main bg-ground font-bold text-main'
                  : 'border-light bg-white text-side'
              "
              @click="selectedRoundIndex = index"
            >
              <span class="text-xs font-bold tabular-nums text-dull">
                {{ String(round.round_number).padStart(2, "0") }}
              </span>
              <span class="truncate">{{ round.lemma }}</span>
            </button>
          </div>

          <div v-if="activeRound" class="space-y-4 min-w-0">
            <div class="border border-light bg-white p-4 space-y-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="badge-side">{{ formatModality(activeRound.modality) }}</span>
                <span class="text-xs font-bold text-dull tabular-nums">
                  Round {{ activeRound.round_number }}
                </span>
              </div>

              <p class="text-base font-bold text-main">{{ activeRound.prompt }}</p>

              <div
                v-if="activeRound.modality === 'WORD_TO_IMAGE'"
                class="grid grid-cols-2 gap-3"
              >
                <div
                  v-for="(option, optIndex) in activeRound.options"
                  :key="optIndex"
                  class="border p-2 bg-white space-y-2"
                  :class="option === activeRound.correct_option ? 'border-main' : 'border-light'"
                >
                  <img
                    :src="option"
                    :alt="`Option ${optIndex + 1}`"
                    class="w-full aspect-video object-contain bg-ground"
                  />
                  <div class="flex items-center justify-between text-xs">
                    <span class="font-medium text-side tabular-nums">Image {{ optIndex + 1 }}</span>
                    <span
                      v-if="option === activeRound.correct_option"
                      class="inline-flex items-center gap-1 font-bold text-main"
                    >
                      <Check class="size-3.5" />
                      Correct
                    </span>
                  </div>
                </div>
              </div>

              <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <div
                  v-for="(option, optIndex) in activeRound.options"
                  :key="optIndex"
                  class="border px-3 py-2.5 text-sm flex items-center justify-between gap-2"
                  :class="
                    option === activeRound.correct_option
                      ? 'border-main bg-ground font-bold text-main'
                      : 'border-light bg-white text-side'
                  "
                >
                  <span>{{ option }}</span>
                  <Check
                    v-if="option === activeRound.correct_option"
                    class="size-4 text-main shrink-0"
                  />
                </div>
              </div>

              <div v-if="activeRound.explanation" class="border border-light bg-ground p-3">
                <p class="section-label !mb-1">Explanation</p>
                <p class="text-sm text-side">{{ activeRound.explanation }}</p>
              </div>
            </div>

            <div>
              <h3 class="section-label">Participant Responses</h3>
              <div class="border border-light divide-y divide-light bg-white">
                <div
                  class="hidden sm:grid sm:grid-cols-[1fr_1fr_5rem_6rem] gap-3 px-4 h-9 items-center bg-ground text-xs font-bold text-dull"
                >
                  <span>Player</span>
                  <span>Selected</span>
                  <span>Time</span>
                  <span class="text-right">Points</span>
                </div>
                <div
                  v-for="answer in activeRound.answers"
                  :key="answer.id_user"
                  class="flex flex-col gap-1.5 px-4 py-2.5 sm:grid sm:grid-cols-[1fr_1fr_5rem_6rem] sm:gap-3 sm:items-center"
                >
                  <div class="flex items-center gap-2 min-w-0">
                    <span class="text-sm font-medium text-main truncate">
                      @{{ answer.user_name }}
                    </span>
                    <span v-if="getRegionName(answer.dialect_code)" class="badge-side shrink-0">
                      {{ getRegionName(answer.dialect_code) }}
                    </span>
                  </div>
                  <span
                    class="text-sm truncate"
                    :class="answer.selected_option ? 'text-side' : 'text-dull'"
                  >
                    {{ formatSelectedOption(activeRound, answer) }}
                  </span>
                  <span class="text-xs text-dull tabular-nums">
                    {{ answer.time_spent_ms.toLocaleString() }} ms
                  </span>
                  <div class="flex items-center sm:justify-end gap-1.5">
                    <Check v-if="answer.is_correct" class="size-3.5 text-main shrink-0" />
                    <Minus v-else class="size-3.5 text-dull shrink-0" />
                    <span
                      class="text-sm tabular-nums"
                      :class="answer.is_correct ? 'font-bold text-main' : 'text-dull'"
                    >
                      +{{ answer.points_earned }} pts
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  </AppDialog>
</template>
