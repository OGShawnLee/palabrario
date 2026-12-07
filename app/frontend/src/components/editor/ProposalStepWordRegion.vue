<script setup lang="ts">
import { ref } from "vue"
import { Search } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import { REGIONS } from "@/data/regions"
import { WordGender, type WordSearchResult } from "@bindings/palabrario/pkg/models/index.js"

const POS_OPTIONS = [
  { value: "sustantivo", label: "Noun" },
  { value: "verbo", label: "Verb" },
  { value: "adjetivo", label: "Adjective" },
  { value: "adverbio", label: "Adverb" },
  { value: "modismo", label: "Idiom" },
  { value: "interjección", label: "Interjection" },
]

const GENDER_OPTIONS: Array<{ value: WordGender; label: string }> = [
  { value: WordGender.GenderNeutral, label: "Neutral" },
  { value: WordGender.GenderMale, label: "Masculine" },
  { value: WordGender.GenderFemale, label: "Feminine" },
  { value: WordGender.GenderAmbiguous, label: "Ambiguous" },
]

defineProps<{
  isStep1Valid: boolean
}>()

const emit = defineEmits<{
  next: []
}>()

const mode = defineModel<"new-word" | "add-sense">("mode", { required: true })
const selectedWord = defineModel<WordSearchResult | null>("selectedWord", { required: true })
const lemma = defineModel<string>("lemma", { required: true })
const partOfSpeech = defineModel<string>("partOfSpeech", { required: true })
const gender = defineModel<WordGender>("gender", { required: true })
const originRegionCode = defineModel<string>("originRegionCode", { required: true })
const etymology = defineModel<string>("etymology", { required: true })
const friendlyBlurb = defineModel<string>("friendlyBlurb", { required: true })
const regionCode = defineModel<string>("regionCode", { required: true })

const showWordDetails = ref(false)
const wordQuery = ref("")
const wordResults = ref<WordSearchResult[]>([])
const isSearchingWords = ref(false)
const wordSearchError = ref<string | null>(null)

async function searchExistingWords() {
  const q = wordQuery.value.trim()
  if (!q) {
    wordResults.value = []
    return
  }
  isSearchingWords.value = true
  wordSearchError.value = null
  try {
    wordResults.value = await api.dictionary.searchWords(q, "", 10)
  } catch (err) {
    wordSearchError.value =
      err instanceof Error && err.message ? err.message : "Unable to search dictionary."
  } finally {
    isSearchingWords.value = false
  }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <div class="flex flex-col gap-2">
      <p class="section-label !mb-0">Proposal type</p>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <button
          type="button"
          :class="mode === 'new-word' ? 'button-main' : 'button-side'"
          :aria-pressed="mode === 'new-word'"
          @click="mode = 'new-word'"
        >
          New Word + Initial Sense
        </button>
        <button
          type="button"
          :class="mode === 'add-sense' ? 'button-main' : 'button-side'"
          :aria-pressed="mode === 'add-sense'"
          @click="mode = 'add-sense'"
        >
          Add Sense to Existing Word
        </button>
      </div>
    </div>

    <template v-if="mode === 'add-sense'">
      <div class="flex flex-col gap-3 border border-light bg-ground p-4">
        <FormField field-id="existing-word-search" label="Find existing word">
          <div class="flex gap-2">
            <input
              id="existing-word-search"
              v-model="wordQuery"
              type="text"
              aria-label="Find existing word"
              placeholder="Search by Spanish lemma..."
              class="field flex-1 bg-white"
              @keydown.enter.prevent="searchExistingWords"
            />
            <button
              type="button"
              class="button-side inline-flex items-center gap-2"
              :disabled="isSearchingWords"
              @click="searchExistingWords"
            >
              <Search class="size-4" />
              <span>{{ isSearchingWords ? "Searching..." : "Search" }}</span>
            </button>
          </div>
        </FormField>

        <div
          v-if="wordSearchError"
          role="alert"
          class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
        >
          {{ wordSearchError }}
        </div>

        <div
          v-if="selectedWord"
          class="border border-main bg-white p-3 flex items-center justify-between gap-3"
        >
          <div class="flex flex-col">
            <span class="text-sm font-bold text-main">
              {{ selectedWord.lemma }} · {{ selectedWord.part_of_speech }}
            </span>
            <span class="text-xs text-side">{{ selectedWord.short_definition }}</span>
          </div>
          <button
            type="button"
            class="button-side button--small"
            @click="selectedWord = null"
          >
            Change
          </button>
        </div>

        <ul
          v-else-if="wordResults.length > 0"
          class="border border-light divide-y divide-light bg-white"
        >
          <li
            v-for="item in wordResults"
            :key="item.id_word"
            class="p-3 flex items-center justify-between gap-3"
          >
            <div class="flex flex-col">
              <span class="text-sm font-bold text-main">
                {{ item.lemma }}
                <span class="font-normal text-dull">({{ item.part_of_speech }})</span>
              </span>
              <span class="text-xs text-side">{{ item.short_definition }}</span>
            </div>
            <button
              type="button"
              class="button-side button--small"
              @click="selectedWord = item"
            >
              Select
            </button>
          </li>
        </ul>
      </div>
    </template>

    <template v-else>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <FormField field-id="word-lemma" label="Lemma">
          <input
            id="word-lemma"
            v-model="lemma"
            type="text"
            required
            aria-label="Lemma"
            placeholder="e.g. chamba"
            class="field w-full"
          />
        </FormField>

        <FormField field-id="word-pos" label="Part of speech">
          <select
            id="word-pos"
            v-model="partOfSpeech"
            aria-label="Part of speech"
            class="field w-full bg-white"
          >
            <option v-for="pos in POS_OPTIONS" :key="pos.value" :value="pos.value">
              {{ pos.label }}
            </option>
          </select>
        </FormField>

        <FormField field-id="word-gender" label="Grammatical gender">
          <select
            id="word-gender"
            v-model="gender"
            aria-label="Grammatical gender"
            class="field w-full bg-white"
          >
            <option
              v-for="opt in GENDER_OPTIONS"
              :key="opt.value"
              :value="opt.value"
            >
              {{ opt.label }}
            </option>
          </select>
        </FormField>
      </div>

      <div class="flex flex-col gap-3">
        <button
          type="button"
          class="text-xs font-bold text-main underline self-start bg-transparent"
          @click="showWordDetails = !showWordDetails"
        >
          {{
            showWordDetails
              ? "Hide optional etymology & origin"
              : "+ Add etymology, cultural blurb & origin region"
          }}
        </button>

        <div
          v-if="showWordDetails"
          class="border border-light bg-ground p-4 flex flex-col gap-4"
        >
          <FormField field-id="word-origin-region" label="Endemic origin region (optional)">
            <select
              id="word-origin-region"
              v-model="originRegionCode"
              aria-label="Endemic origin region (optional)"
              class="field w-full bg-white"
            >
              <option value="">General / unspecified</option>
              <option v-for="region in REGIONS" :key="region.code" :value="region.code">
                {{ region.name }}
              </option>
            </select>
          </FormField>

          <FormField field-id="word-etymology" label="Etymology (optional)">
            <textarea
              id="word-etymology"
              v-model="etymology"
              rows="2"
              aria-label="Etymology (optional)"
              placeholder="Historical or indigenous linguistic root..."
              class="field !h-auto min-h-20 py-3 w-full resize-none bg-white auto-grow-textarea"
            />
          </FormField>

          <FormField field-id="word-friendly-blurb" label="Editorial blurb (optional)">
            <textarea
              id="word-friendly-blurb"
              v-model="friendlyBlurb"
              rows="2"
              aria-label="Editorial blurb (optional)"
              placeholder="Engaging narrative explaining the soul of the word..."
              class="field !h-auto min-h-20 py-3 w-full resize-none bg-white auto-grow-textarea"
            />
          </FormField>
        </div>
      </div>
    </template>

    <div class="flex flex-col gap-2">
      <p class="section-label !mb-0">Sense dialect region</p>
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
        <button
          v-for="region in REGIONS"
          :key="region.code"
          type="button"
          class="button--small"
          :class="regionCode === region.code ? 'button-main' : 'button-side'"
          :aria-pressed="regionCode === region.code"
          @click="regionCode = region.code"
        >
          {{ region.name }}
        </button>
      </div>
    </div>

    <div class="flex justify-end pt-2 border-t border-light">
      <button
        type="button"
        class="button-main"
        :disabled="!isStep1Valid"
        @click="emit('next')"
      >
        Continue to Definition
      </button>
    </div>
  </div>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
