<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"
import { api } from "@/api"
import ArenaPodium from "@/components/arena/ArenaPodium.vue"
import ArenaQuestionStage from "@/components/arena/ArenaQuestionStage.vue"
import ArenaRoomLobby from "@/components/arena/ArenaRoomLobby.vue"
import ArenaRoundResult from "@/components/arena/ArenaRoundResult.vue"
import { breadcrumbLeafLabel } from "@/components/ui/AppBreadcrumb.vue"
import { useAuth } from "@/composables/useAuth"
import {
  type ArenaQuestion,
  type ArenaRoomState,
  MatchStatus,
  type MatchSummary,
  type RoundResultPayload,
} from "@bindings/palabrario/pkg/models/index.js"

type RoomStage =
  | "CONNECTING"
  | "WAITING"
  | "COUNTDOWN"
  | "QUESTION"
  | "ROUND_RESULT"
  | "PODIUM"
  | "ERROR"

const ROOM_CODE_PATTERN = /^[A-Z0-9]{6}$/

const route = useRoute()
const router = useRouter()
const { currentUser } = useAuth()

const roomCode = computed(() =>
  String(route.params.roomCode ?? "").trim().replace(/^#/, "").toUpperCase(),
)
const currentUserId = computed(() => currentUser.value?.id_user ?? null)

const stage = ref<RoomStage>("CONNECTING")
const roomState = ref<ArenaRoomState | null>(null)
const countdownSeconds = ref(3)
const currentQuestion = ref<ArenaQuestion | null>(null)
const roundResult = ref<RoundResultPayload | null>(null)
const podiumSummary = ref<MatchSummary | null>(null)
const selectedOption = ref<string | null>(null)

const isStartingMatch = ref(false)
const isSubmittingAnswer = ref(false)
const isDisconnected = ref(false)
const isReconnecting = ref(false)
const actionError = ref("")
const errorMessage = ref("")

const hasLeftDeliberately = ref(false)
const hasPodiumArrived = ref(false)

let countdownTimer: ReturnType<typeof setInterval> | null = null
let unsubEvent: (() => void) | null = null
let unsubClosed: (() => void) | null = null

function clearCountdown() {
  if (countdownTimer !== null) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
}

function cleanupListeners() {
  unsubEvent?.()
  unsubEvent = null
  unsubClosed?.()
  unsubClosed = null
}

function startCountdown(initialSeconds: number) {
  clearCountdown()
  countdownSeconds.value = Math.max(1, initialSeconds || 3)
  stage.value = "COUNTDOWN"

  countdownTimer = setInterval(() => {
    if (countdownSeconds.value > 1) {
      countdownSeconds.value -= 1
    } else {
      clearCountdown()
    }
  }, 1000)
}

function registerListeners() {
  cleanupListeners()

  unsubEvent = api.arena.onRoomEvent((event) => {
    switch (event.type) {
      case "ROOM_STATE":
        roomState.value = event.payload
        isDisconnected.value = false
        if (
          stage.value === "CONNECTING" ||
          event.payload.status === MatchStatus.MatchStatusWaiting
        ) {
          stage.value = "WAITING"
        }
        break

      case "COUNTDOWN":
        isDisconnected.value = false
        actionError.value = ""
        startCountdown(event.payload.seconds)
        break

      case "QUESTION":
        clearCountdown()
        currentQuestion.value = event.payload
        roundResult.value = null
        selectedOption.value = null
        isSubmittingAnswer.value = false
        actionError.value = ""
        isDisconnected.value = false
        stage.value = "QUESTION"
        break

      case "ROUND_RESULT":
        clearCountdown()
        roundResult.value = event.payload
        if (roomState.value) {
          roomState.value = {
            ...roomState.value,
            participants: event.payload.leaderboard,
          }
        }
        isDisconnected.value = false
        stage.value = "ROUND_RESULT"
        break

      case "PODIUM":
        clearCountdown()
        hasPodiumArrived.value = true
        isDisconnected.value = false
        actionError.value = ""
        podiumSummary.value = event.payload
        stage.value = "PODIUM"
        break

      case "ERROR":
        clearCountdown()
        errorMessage.value = event.payload.error || "Room unavailable."
        stage.value = "ERROR"
        isDisconnected.value = false
        breadcrumbLeafLabel.value = null
        break
    }
  })

  unsubClosed = api.arena.onRoomClosed(() => {
    if (
      hasPodiumArrived.value ||
      hasLeftDeliberately.value ||
      stage.value === "PODIUM" ||
      stage.value === "ERROR"
    ) {
      return
    }
    isDisconnected.value = true
  })
}

async function connectToRoom(code: string) {
  if (!ROOM_CODE_PATTERN.test(code)) {
    errorMessage.value = "Invalid room code."
    stage.value = "ERROR"
    breadcrumbLeafLabel.value = null
    return
  }

  hasLeftDeliberately.value = false
  hasPodiumArrived.value = false
  isDisconnected.value = false
  actionError.value = ""
  errorMessage.value = ""
  stage.value = "CONNECTING"
  breadcrumbLeafLabel.value = `#${code}`

  registerListeners()

  try {
    await api.arena.connectRoom(code)
  } catch (error) {
    cleanupListeners()
    clearCountdown()
    errorMessage.value = error instanceof Error ? error.message : "Could not connect to the room."
    stage.value = "ERROR"
    breadcrumbLeafLabel.value = null
  }
}

async function handleReconnect() {
  if (isReconnecting.value) return
  isReconnecting.value = true
  actionError.value = ""
  try {
    await api.arena.connectRoom(roomCode.value)
    isDisconnected.value = false
  } catch (error) {
    clearCountdown()
    cleanupListeners()
    errorMessage.value =
      error instanceof Error ? error.message : "Could not reconnect to the room."
    stage.value = "ERROR"
    isDisconnected.value = false
    breadcrumbLeafLabel.value = null
  } finally {
    isReconnecting.value = false
  }
}

async function handleStartMatch() {
  if (isStartingMatch.value) return
  isStartingMatch.value = true
  actionError.value = ""
  try {
    await api.arena.startMatch()
  } catch (error) {
    actionError.value = error instanceof Error ? error.message : "Could not start the match."
  } finally {
    isStartingMatch.value = false
  }
}

async function handleSubmitAnswer(option: string) {
  if (!currentQuestion.value || selectedOption.value !== null || isSubmittingAnswer.value) return
  selectedOption.value = option
  isSubmittingAnswer.value = true
  actionError.value = ""
  try {
    await api.arena.submitAnswer(currentQuestion.value.round_number, option)
  } catch (error) {
    selectedOption.value = null
    actionError.value = error instanceof Error ? error.message : "Could not submit answer."
  } finally {
    isSubmittingAnswer.value = false
  }
}

function handleLeaveRoom() {
  hasLeftDeliberately.value = true
  clearCountdown()
  cleanupListeners()
  void api.arena.leaveRoom()
  breadcrumbLeafLabel.value = null
  void router.push({ name: "arena" })
}

watch(roomCode, (nextCode, prevCode) => {
  if (!nextCode || nextCode === prevCode) return
  void api.arena.leaveRoom()
  void connectToRoom(nextCode)
})

onMounted(() => {
  void connectToRoom(roomCode.value)
})

onBeforeUnmount(() => {
  clearCountdown()
  cleanupListeners()
  if (!hasLeftDeliberately.value) {
    hasLeftDeliberately.value = true
    void api.arena.leaveRoom()
  }
  breadcrumbLeafLabel.value = null
})
</script>

<template>
  <main class="flex-1 w-full max-w-6xl mx-auto px-4 pt-8 pb-20 space-y-6">
    <div
      v-if="stage === 'COUNTDOWN' || stage === 'QUESTION' || stage === 'ROUND_RESULT'"
      class="flex items-center justify-between gap-4 border-b border-light pb-4"
    >
      <div class="flex items-center gap-3 min-w-0">
        <span class="badge-side tabular-nums">#{{ roomCode }}</span>
        <span v-if="roomState?.deck_title" class="text-sm font-medium text-side truncate">
          {{ roomState.deck_title }}
        </span>
      </div>
      <button
        type="button"
        class="button-side--light button--small cursor-pointer shrink-0"
        @click="handleLeaveRoom"
      >
        Leave Room
      </button>
    </div>

    <div
      v-if="isDisconnected && stage !== 'PODIUM' && stage !== 'ERROR'"
      class="border border-main bg-white p-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
      role="alert"
    >
      <div>
        <p class="text-sm font-bold text-main">Connection lost</p>
        <p class="text-xs text-side">
          Your spot is held for 10 seconds. Reconnect to resume the match.
        </p>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          class="button-side--light button--small cursor-pointer"
          @click="handleLeaveRoom"
        >
          Leave
        </button>
        <button
          type="button"
          class="button-main button--small cursor-pointer"
          :disabled="isReconnecting"
          @click="handleReconnect"
        >
          {{ isReconnecting ? "Reconnecting..." : "Reconnect" }}
        </button>
      </div>
    </div>

    <p v-if="actionError" class="border border-main bg-white p-3 text-sm text-main" role="alert">
      {{ actionError }}
    </p>

    <div
      v-if="stage === 'CONNECTING'"
      class="border border-light bg-white p-8 text-sm text-dull"
    >
      Connecting to room #{{ roomCode }}...
    </div>

    <div
      v-else-if="stage === 'ERROR'"
      class="border border-main bg-white p-6 sm:p-8 space-y-4"
      role="alert"
    >
      <h1 class="text-2xl font-black text-main">Room unavailable</h1>
      <p class="text-sm text-side">{{ errorMessage }}</p>
      <RouterLink to="/arena" class="button-main">
        ← Back to Arena
      </RouterLink>
    </div>

    <ArenaRoomLobby
      v-else-if="stage === 'WAITING' && roomState"
      :room-state="roomState"
      :current-user-id="currentUserId"
      :is-starting="isStartingMatch"
      @start="handleStartMatch"
      @leave="handleLeaveRoom"
    />

    <section
      v-else-if="stage === 'COUNTDOWN'"
      class="bg-main text-white border border-light px-6 py-16 sm:py-24 text-center space-y-6"
    >
      <p class="text-sm font-bold text-light">Get ready</p>
      <p class="text-7xl sm:text-8xl font-black tracking-tight tabular-nums">
        {{ countdownSeconds }}
      </p>
      <div v-if="roomState" class="space-y-1">
        <p class="text-xl sm:text-2xl font-bold">{{ roomState.deck_title }}</p>
        <p class="text-sm text-light tabular-nums">
          {{ roomState.total_rounds }} rounds · {{ roomState.round_time_sec }}s timer ·
          {{ roomState.participants.length }} players
        </p>
      </div>
    </section>

    <ArenaQuestionStage
      v-else-if="stage === 'QUESTION' && currentQuestion && roomState"
      :question="currentQuestion"
      :total-rounds="roomState.total_rounds"
      :participants="roomState.participants"
      :selected-option="selectedOption"
      :is-submitting="isSubmittingAnswer"
      :current-user-id="currentUserId"
      @submit="handleSubmitAnswer"
    />

    <ArenaRoundResult
      v-else-if="stage === 'ROUND_RESULT' && currentQuestion && roundResult && roomState"
      :question="currentQuestion"
      :round-result="roundResult"
      :selected-option="selectedOption"
      :total-rounds="roomState.total_rounds"
      :current-user-id="currentUserId"
    />

    <ArenaPodium
      v-else-if="stage === 'PODIUM' && podiumSummary"
      :summary="podiumSummary"
      :current-user-id="currentUserId"
    />
  </main>
</template>
