<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, shallowRef, watch } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"
import { api } from "@/api"
import ArenaPodium from "@/components/arena/ArenaPodium.vue"
import ArenaQuestionStage from "@/components/arena/ArenaQuestionStage.vue"
import ArenaRoomLobby from "@/components/arena/ArenaRoomLobby.vue"
import ArenaRoundResult from "@/components/arena/ArenaRoundResult.vue"
import { breadcrumbLeafLabel } from "@/components/ui/AppBreadcrumb.vue"
import { useAuth } from "@/composables/useAuth"
import {
  createInitialArenaRoomState,
  transitionArenaRoom,
  type ArenaRoomEvent,
  type ArenaRoomMachineState,
} from "@/machines/arenaRoom.machine"

const ROOM_CODE_PATTERN = /^[A-Z0-9]{6}$/

const route = useRoute()
const router = useRouter()
const { currentUser } = useAuth()

const roomCode = computed(() =>
  String(route.params.roomCode ?? "").trim().replace(/^#/, "").toUpperCase(),
)
const currentUserId = computed(() => currentUser.value?.id_user ?? null)

const state = shallowRef<ArenaRoomMachineState>(createInitialArenaRoomState())

function dispatch(event: ArenaRoomEvent) {
  state.value = transitionArenaRoom(state.value, event)
}

const stage = computed(() => state.value.stage)
const roomState = computed(() => state.value.roomState)
const countdownSeconds = computed(() => state.value.countdownSeconds)
const currentQuestion = computed(() => state.value.currentQuestion)
const roundResult = computed(() => state.value.roundResult)
const podiumSummary = computed(() => state.value.podiumSummary)
const selectedOption = computed(() => state.value.selectedOption)
const isStartingMatch = computed(() => state.value.isStartingMatch)
const isSubmittingAnswer = computed(() => state.value.isSubmittingAnswer)
const isDisconnected = computed(() => state.value.connection === "DISCONNECTED")
const isReconnecting = computed(() => state.value.connection === "RECONNECTING")
const actionError = computed(() => state.value.actionError)
const errorMessage = computed(() => state.value.errorMessage)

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
  dispatch({ type: "COUNTDOWN", seconds: initialSeconds })

  countdownTimer = setInterval(() => {
    if (state.value.countdownSeconds > 1) {
      dispatch({ type: "COUNTDOWN_TICK" })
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
        dispatch({ type: "ROOM_STATE", payload: event.payload })
        break

      case "COUNTDOWN":
        startCountdown(event.payload.seconds)
        break

      case "QUESTION":
        clearCountdown()
        dispatch({ type: "QUESTION", payload: event.payload })
        break

      case "ROUND_RESULT":
        clearCountdown()
        dispatch({ type: "ROUND_RESULT", payload: event.payload })
        break

      case "PODIUM":
        clearCountdown()
        dispatch({ type: "PODIUM", payload: event.payload })
        break

      case "ERROR":
        clearCountdown()
        dispatch({ type: "SERVER_ERROR", error: event.payload.error })
        breadcrumbLeafLabel.value = null
        break
    }
  })

  unsubClosed = api.arena.onRoomClosed(() => {
    dispatch({ type: "WS_CLOSED" })
  })
}

async function connectToRoom(code: string) {
  if (!ROOM_CODE_PATTERN.test(code)) {
    dispatch({ type: "CONNECT_REQUEST", codeValid: false, errorMessage: "Invalid room code." })
    breadcrumbLeafLabel.value = null
    return
  }

  dispatch({ type: "CONNECT_REQUEST", codeValid: true })
  breadcrumbLeafLabel.value = `#${code}`

  registerListeners()

  try {
    await api.arena.connectRoom(code)
  } catch (error) {
    cleanupListeners()
    clearCountdown()
    dispatch({
      type: "CONNECT_FAILED",
      errorMessage: error instanceof Error ? error.message : "Could not connect to the room.",
    })
    breadcrumbLeafLabel.value = null
  }
}

async function handleReconnect() {
  if (state.value.connection === "RECONNECTING") return
  dispatch({ type: "RECONNECT_REQUEST" })
  try {
    await api.arena.connectRoom(roomCode.value)
    dispatch({ type: "RECONNECT_SUCCESS" })
  } catch (error) {
    clearCountdown()
    cleanupListeners()
    dispatch({
      type: "RECONNECT_FAILED",
      errorMessage: error instanceof Error ? error.message : "Could not reconnect to the room.",
    })
    breadcrumbLeafLabel.value = null
  }
}

async function handleStartMatch() {
  if (state.value.stage !== "WAITING" || state.value.isStartingMatch) return
  dispatch({ type: "START_MATCH_REQUEST" })
  try {
    await api.arena.startMatch()
    dispatch({ type: "START_MATCH_SETTLED" })
  } catch (error) {
    dispatch({
      type: "START_MATCH_SETTLED",
      error: error instanceof Error ? error.message : "Could not start the match.",
    })
  }
}

async function handleSubmitAnswer(option: string) {
  if (
    state.value.stage !== "QUESTION" ||
    !state.value.currentQuestion ||
    state.value.selectedOption !== null ||
    state.value.isSubmittingAnswer
  ) {
    return
  }
  const roundNumber = state.value.currentQuestion.round_number
  dispatch({ type: "ANSWER_SUBMIT_REQUEST", option })
  try {
    await api.arena.submitAnswer(roundNumber, option)
    dispatch({ type: "ANSWER_SUBMIT_SETTLED" })
  } catch (error) {
    dispatch({
      type: "ANSWER_SUBMIT_SETTLED",
      error: error instanceof Error ? error.message : "Could not submit answer.",
    })
  }
}

function handleLeaveRoom() {
  dispatch({ type: "LEAVE_DELIBERATELY" })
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
  if (!state.value.hasLeftDeliberately) {
    dispatch({ type: "LEAVE_DELIBERATELY" })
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
