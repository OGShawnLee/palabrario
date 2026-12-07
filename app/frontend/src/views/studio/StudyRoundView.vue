<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue"
import { RouterLink, useRoute } from "vue-router"
import { api } from "@/api"
import AchievementDetailDialog from "@/components/mastery/AchievementDetailDialog.vue"
import StudyQuestionStage from "@/components/studio/StudyQuestionStage.vue"
import StudyReviewReveal from "@/components/studio/StudyReviewReveal.vue"
import StudyRoundDossier from "@/components/studio/StudyRoundDossier.vue"
import { useAuth } from "@/composables/useAuth"
import {
  createInitialStudyRoundState,
  getCurrentQuestion,
  hasMoreQuestions,
  studyRoundReducer,
  type StudyRoundEvent,
} from "@/machines/studyRound.machine"
import type { AchievementStatus } from "@bindings/palabrario/pkg/models/index.js"

type RoundMode = "AUTO" | "DUE" | "PRACTICE"

const route = useRoute()
const { currentUser, setUser } = useAuth()

const state = ref(createInitialStudyRoundState())
const isAchievementModalOpen = ref(false)
const selectedAchievement = ref<AchievementStatus | null>(null)

function dispatch(event: StudyRoundEvent) {
  const next = studyRoundReducer(state.value, event)
  state.value = next
  return next
}

function parseDeckIdQuery(raw: unknown): number | undefined {
  const val = Array.isArray(raw) ? raw[0] : raw
  if (typeof val !== "string" || !/^\d+$/.test(val.trim())) return undefined
  const num = Number(val.trim())
  return Number.isSafeInteger(num) && num > 0 ? num : undefined
}

function parseModeQuery(raw: unknown): RoundMode {
  const val = Array.isArray(raw) ? raw[0] : raw
  if (val === "DUE" || val === "PRACTICE" || val === "AUTO") return val
  return "AUTO"
}

const routeDeckId = computed(() => parseDeckIdQuery(route.query.deckId))
const routeMode = computed(() => parseModeQuery(route.query.mode))
const currentQuestion = computed(() => getCurrentQuestion(state.value))
const isLastStep = computed(() => !hasMoreQuestions(state.value))

function syncUserStats(stats: { total_xp: number; current_level: number; current_streak: number }) {
  if (!currentUser.value) return
  setUser({
    ...currentUser.value,
    total_xp: stats.total_xp,
    current_level: stats.current_level,
    current_streak: stats.current_streak,
  })
}

async function startRound(modeOverride?: RoundMode) {
  const deckId = routeDeckId.value
  const mode = modeOverride ?? routeMode.value
  dispatch({ type: "LOAD_START", deckId: deckId ?? null, mode })

  try {
    const payload = await api.mastery.startStudyRound({
      id_deck: deckId,
      limit: 10,
      mode,
    })
    dispatch({ type: "LOAD_SUCCESS", payload, nowMs: Date.now() })
  } catch (error) {
    const message =
      error instanceof Error && error.message
        ? error.message
        : "Unable to start your study round. Please try again."
    dispatch({ type: "LOAD_ERROR", message })
  }
}

async function submitAnswer(selectedOption: string) {
  const question = currentQuestion.value
  const roundId = state.value.roundId
  if (!question || !roundId || state.value.phase !== "QUESTION") return

  const elapsedMs = Math.max(0, Date.now() - state.value.questionStartedAtMs)
  const usedHint = state.value.usedHintForCurrent
  const isRedemption = state.value.inRedemptionPass

  dispatch({ type: "SUBMIT_START", selectedOption })
  try {
    const result = await api.mastery.submitRoundAnswer(roundId, {
      id_sense: question.id_sense,
      selected_option: selectedOption,
      used_hint: usedHint,
      is_redemption: isRedemption,
      time_spent_ms: elapsedMs,
    })
    dispatch({ type: "SUBMIT_SUCCESS", result })
    syncUserStats({
      total_xp: result.new_total_xp,
      current_level: result.new_level,
      current_streak: result.current_streak,
    })
  } catch (error) {
    const message =
      error instanceof Error && error.message
        ? error.message
        : "Unable to submit answer. Please try again."
    dispatch({ type: "SUBMIT_ERROR", message })
  }
}

function handleSubmitTyped() {
  const value = state.value.typedAnswer.trim()
  if (!value) return
  void submitAnswer(value)
}

async function handleNext() {
  if (state.value.phase !== "REVIEW_REVEAL") return
  const nextState = dispatch({ type: "NEXT_QUESTION", nowMs: Date.now() })

  if (nextState.phase === "COMPLETING" && nextState.roundId) {
    try {
      const summary = await api.mastery.completeStudyRound(nextState.roundId)
      dispatch({ type: "COMPLETE_SUCCESS", summary })
      syncUserStats({
        total_xp: summary.new_total_xp,
        current_level: summary.new_level,
        current_streak: summary.current_streak,
      })
    } catch (error) {
      const message =
        error instanceof Error && error.message
          ? error.message
          : "Unable to finalize your study round. Please try again."
      dispatch({ type: "COMPLETE_ERROR", message })
    }
  }
}

function openAchievementModal(badge: AchievementStatus) {
  selectedAchievement.value = badge
  isAchievementModalOpen.value = true
}

function isEditableTarget(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null
  if (!el) return false
  return el.tagName === "INPUT" || el.tagName === "TEXTAREA" || el.isContentEditable
}

function handleQuestionKeydown(event: KeyboardEvent) {
  if (!currentQuestion.value) return
  if (event.key === "h" || event.key === "H") {
    if (!state.value.hintRevealed && currentQuestion.value.hint_text) {
      event.preventDefault()
      dispatch({ type: "USE_HINT" })
    }
    return
  }

  const isTypedActive =
    currentQuestion.value.accepts_typed_input && !state.value.preferChoicesOverTyped
  if (isTypedActive) return

  const idx = Number(event.key) - 1
  if (!Number.isInteger(idx) || idx < 0 || idx > 3) return
  const option = currentQuestion.value.options[idx]
  if (option !== undefined) {
    event.preventDefault()
    void submitAnswer(option)
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (isAchievementModalOpen.value) return
  if (event.ctrlKey || event.metaKey || event.altKey) return
  if (isEditableTarget(event.target)) return

  if (state.value.phase === "QUESTION") {
    handleQuestionKeydown(event)
  } else if (state.value.phase === "REVIEW_REVEAL" && event.key === "Enter") {
    event.preventDefault()
    void handleNext()
  }
}

watch(
  [routeDeckId, routeMode],
  () => {
    void startRound()
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener("keydown", handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener("keydown", handleKeydown)
})
</script>

<template>
  <main class="flex-1 w-full max-w-5xl mx-auto px-4 pt-8 pb-24 flex flex-col gap-8">
    <!-- Loading State -->
    <div v-if="state.phase === 'LOADING'" class="border border-light bg-ground p-8 text-sm text-dull">
      Preparing your study round...
    </div>

    <!-- Empty State -->
    <section
      v-else-if="state.phase === 'EMPTY'"
      class="border border-main bg-white p-8 flex flex-col items-start gap-4"
    >
      <div class="section-label !mb-0">Study Round</div>
      <h1 class="text-2xl sm:text-3xl font-black text-main tracking-tight">
        Nothing due right now
      </h1>
      <p class="text-sm text-side max-w-xl leading-relaxed">
        You have cleared all due cards for this selection. Switch to Practice Mode to drill anyway, or pick another deck.
      </p>
      <div class="flex flex-wrap items-center gap-3 pt-2">
        <button
          v-if="state.mode === 'DUE'"
          type="button"
          class="button-main cursor-pointer"
          @click="startRound('PRACTICE')"
        >
          Practice Anyway
        </button>
        <RouterLink to="/decks" class="button-side">
          Browse Decks
        </RouterLink>
        <RouterLink to="/studio" class="button-side">
          Back to Studio
        </RouterLink>
      </div>
    </section>

    <!-- Error State -->
    <section
      v-else-if="state.phase === 'ERROR'"
      role="alert"
      class="border border-main bg-white p-8 flex flex-col items-start gap-4"
    >
      <div class="section-label !mb-0">Study Round Error</div>
      <h1 class="text-2xl font-black text-main tracking-tight">Unable to continue round</h1>
      <p class="text-sm text-side">{{ state.errorMessage }}</p>
      <div class="flex flex-wrap items-center gap-3">
        <button type="button" class="button-main cursor-pointer" @click="startRound()">
          Retry
        </button>
        <RouterLink to="/studio" class="button-side">Back to Studio</RouterLink>
      </div>
    </section>

    <!-- Question / Submitting Phase -->
    <template v-else-if="(state.phase === 'QUESTION' || state.phase === 'SUBMITTING') && currentQuestion">
      <div
        v-if="state.errorMessage"
        role="alert"
        class="border border-main bg-white p-4 text-sm text-main"
      >
        {{ state.errorMessage }}
      </div>
      <StudyQuestionStage
        :question="currentQuestion"
        :state="state"
        :is-submitting="state.phase === 'SUBMITTING'"
        @select-option="submitAnswer"
        @submit-typed="handleSubmitTyped"
        @update-typed="dispatch({ type: 'SET_TYPED_ANSWER', value: $event })"
        @use-hint="dispatch({ type: 'USE_HINT' })"
        @switch-to-choices="dispatch({ type: 'SWITCH_TO_CHOICES' })"
      />
    </template>

    <!-- Review Reveal / Completing Phase -->
    <StudyReviewReveal
      v-else-if="(state.phase === 'REVIEW_REVEAL' || state.phase === 'COMPLETING') && state.lastAnswerResult && currentQuestion"
      :result="state.lastAnswerResult"
      :question="currentQuestion"
      :is-last-step="isLastStep"
      :in-redemption-pass="state.inRedemptionPass"
      :is-completing="state.phase === 'COMPLETING'"
      @next="handleNext"
      @inspect-achievement="openAchievementModal"
    />

    <!-- Round Dossier Phase -->
    <StudyRoundDossier
      v-else-if="state.phase === 'ROUND_DOSSIER' && state.summary"
      :summary="state.summary"
      @play-again="startRound"
      @inspect-achievement="openAchievementModal"
    />

    <AchievementDetailDialog
      v-model:open="isAchievementModalOpen"
      :achievement="selectedAchievement"
    />
  </main>
</template>
