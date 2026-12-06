<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { RouterLink } from "vue-router"
import { Award, Check, Flame, RotateCcw } from "lucide-vue-next"
import type {
  AchievementStatus,
  RoundAnswerResult,
  StudyRoundQuestion,
} from "@bindings/palabrario/pkg/models/index.js"

const props = defineProps<{
  result: RoundAnswerResult
  question: StudyRoundQuestion
  isLastStep: boolean
  inRedemptionPass: boolean
  isCompleting: boolean
}>()

const emit = defineEmits<{
  next: []
  inspectAchievement: [badge: AchievementStatus]
}>()

const imageFailed = ref(false)

watch(
  () => props.result.id_sense,
  () => {
    imageFailed.value = false
  },
)

const isImageQuestion = computed(() => props.question.modality === "WORD_TO_IMAGE")

const verdictTitle = computed(() => {
  if (props.result.is_correct) {
    return props.result.was_redemption || props.inRedemptionPass ? "Redeemed" : "Correct"
  }
  return "Needs Review — queued for redemption"
})

const prevStage = computed(() => props.result.previous_mastery?.progress_stage || "NEW")
const prevPercent = computed(() => props.result.previous_mastery?.mastery_percentage ?? 0)
const updatedStage = computed(() => props.result.updated_mastery?.progress_stage || "NEW")
const updatedPercent = computed(() => props.result.updated_mastery?.mastery_percentage ?? 0)

const nextIntervalLabel = computed(() => {
  const days = props.result.updated_mastery?.current_interval_days ?? 0
  if (days <= 1) return "Due tomorrow"
  return `Next review in ${days} days`
})

const visibleExamples = computed(() => (props.result.card.examples ?? []).slice(0, 2))
const regionalEquivalents = computed(() => props.result.card.regional_equivalents ?? [])
const unlockedBadges = computed(() => props.result.newly_unlocked_badges ?? [])
</script>

<template>
  <div class="flex flex-col gap-6">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Left Column: Verdict, Answer Comparison, XP & Badges -->
      <div class="lg:col-span-5 flex flex-col gap-4">
        <div
          class="p-5 flex items-center gap-3 rounded-none"
          :class="
            result.is_correct
              ? 'bg-main text-white border border-main'
              : 'bg-ground border-2 border-main text-main'
          "
        >
          <Check v-if="result.is_correct" class="size-5 shrink-0" />
          <RotateCcw v-else class="size-5 shrink-0" />
          <span class="text-base font-black tracking-tight">{{ verdictTitle }}</span>
        </div>

        <section class="border border-light bg-white p-5 flex flex-col gap-4">
          <div class="flex flex-col gap-1.5">
            <span class="text-xs font-bold text-dull">Correct answer</span>
            <div v-if="isImageQuestion && !imageFailed" class="w-full aspect-video bg-ground border border-light overflow-hidden">
              <img
                :src="result.correct_answer"
                :alt="result.card.lemma"
                class="w-full h-full object-cover"
                @error="imageFailed = true"
              />
            </div>
            <p v-else class="text-base font-bold text-main">
              {{ result.correct_answer }}
            </p>
          </div>

          <p v-if="result.explanation" class="text-sm text-side leading-relaxed border-t border-light pt-3">
            {{ result.explanation }}
          </p>

          <!-- XP & Chain Strip -->
          <div class="grid grid-cols-3 divide-x divide-light border border-light bg-ground">
            <div class="p-3 flex flex-col gap-0.5">
              <span class="text-xs text-dull font-medium">Earned</span>
              <span class="text-sm font-black text-main tabular-nums">+{{ result.xp_awarded }} XP</span>
            </div>
            <div class="p-3 flex flex-col gap-0.5">
              <span class="text-xs text-dull font-medium">Chain</span>
              <span class="text-sm font-black text-main tabular-nums inline-flex items-center gap-1">
                <Flame class="size-3.5" />
                <span>×{{ result.current_chain }}</span>
              </span>
            </div>
            <div class="p-3 flex flex-col gap-0.5">
              <span class="text-xs text-dull font-medium">Best</span>
              <span class="text-sm font-black text-main tabular-nums">×{{ result.best_chain }}</span>
            </div>
          </div>
        </section>

        <!-- Unlocked / Progressed Badges -->
        <section v-if="unlockedBadges.length > 0" class="border border-light bg-white p-4 flex flex-col gap-2.5">
          <span class="section-label !mb-0">Achievements Unlocked</span>
          <button
            v-for="badge in unlockedBadges"
            :key="badge.id_achievement"
            type="button"
            class="border border-main bg-ground hover:bg-white p-3 text-left flex items-center justify-between gap-3 cursor-pointer"
            @click="emit('inspectAchievement', badge)"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <Award class="size-4 text-main shrink-0" />
              <div class="min-w-0">
                <p class="text-sm font-bold text-main truncate">{{ badge.name }}</p>
                <p class="text-xs text-dull tabular-nums">{{ badge.tier }} · +{{ badge.xp_reward }} XP</p>
              </div>
            </div>
            <span class="text-xs font-bold text-main shrink-0">Inspect →</span>
          </button>
        </section>
      </div>

      <!-- Right Column: Lexical Editorial Dossier -->
      <article class="lg:col-span-7 border border-light bg-white p-6 flex flex-col gap-5">
        <header class="flex flex-wrap items-start justify-between gap-3 border-b border-light pb-4">
          <div class="flex flex-col gap-1">
            <div class="flex flex-wrap items-center gap-2.5">
              <RouterLink
                :to="`/dictionary/word/${result.card.id_word}`"
                class="text-2xl font-black text-main tracking-tight hover:underline"
              >
                {{ result.card.lemma }}
              </RouterLink>
              <span v-if="result.card.region_name" class="badge-side">
                {{ result.card.region_name }}
              </span>
              <span v-if="result.card.part_of_speech" class="text-xs font-medium text-dull">
                {{ result.card.part_of_speech }}
              </span>
            </div>
            <p v-if="result.card.is_taboo_or_vulgar" class="text-xs font-bold text-main">
              Register note: Informal / sensitive usage
            </p>
          </div>
        </header>

        <!-- Mastery Delta Strip -->
        <div class="border border-light bg-ground p-4 flex flex-col gap-2">
          <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
            <span class="font-bold text-main tabular-nums">
              {{ prevStage }} ({{ prevPercent }}%) → {{ updatedStage }} ({{ updatedPercent }}%)
            </span>
            <span class="text-dull font-medium">{{ nextIntervalLabel }}</span>
          </div>
          <div class="w-full h-1.5 bg-light overflow-hidden">
            <div
              class="h-full bg-main"
              :style="{ width: `${Math.max(0, Math.min(100, updatedPercent))}%` }"
            />
          </div>
        </div>

        <!-- Definition / Friendly Blurb -->
        <div class="flex flex-col gap-2">
          <p class="text-sm sm:text-base text-main leading-relaxed">
            {{ result.card.friendly_blurb || result.card.definition }}
          </p>
        </div>

        <div v-if="result.card.cultural_note" class="border-l-2 border-main pl-3 flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Cultural note</span>
          <p class="text-sm text-side leading-relaxed">{{ result.card.cultural_note }}</p>
        </div>

        <div v-if="result.card.etymology" class="flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Etymology</span>
          <p class="text-sm text-side leading-relaxed">{{ result.card.etymology }}</p>
        </div>

        <div v-if="visibleExamples.length > 0" class="flex flex-col gap-2 border-t border-light pt-4">
          <span class="text-xs font-bold text-dull">Examples</span>
          <p
            v-for="example in visibleExamples"
            :key="example.id_example"
            class="text-sm text-main leading-relaxed"
          >
            “{{ example.sentence }}”
          </p>
        </div>

        <div v-if="regionalEquivalents.length > 0" class="flex flex-col gap-2 border-t border-light pt-4">
          <span class="text-xs font-bold text-dull">Across the Spanish-speaking world</span>
          <div class="flex flex-wrap gap-2">
            <span
              v-for="eq in regionalEquivalents"
              :key="`${eq.id_sense}-${eq.region_name}`"
              class="badge-side"
            >
              {{ eq.lemma }} · {{ eq.region_name }}
            </span>
          </div>
        </div>
      </article>
    </div>

    <!-- Primary Continue CTA -->
    <div class="flex justify-end">
      <button
        type="button"
        class="button-main inline-flex items-center gap-3 cursor-pointer"
        :disabled="isCompleting"
        @click="emit('next')"
      >
        <span>
          {{
            isCompleting
              ? "Finishing round..."
              : isLastStep
                ? "Finish Round & View Dossier →"
                : "Continue →"
          }}
        </span>
        <span class="binding !bg-white !text-main">Enter</span>
      </button>
    </div>
  </div>
</template>
