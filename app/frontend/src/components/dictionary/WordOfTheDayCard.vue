<script setup lang="ts">
import { computed, ref } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"
import EditSenseDialog from "@/components/dictionary/EditSenseDialog.vue"
import EditWordDialog from "@/components/dictionary/EditWordDialog.vue"
import ReportContentDialog from "@/components/dictionary/ReportContentDialog.vue"
import AddToDeckModal from "@/components/studio/AddToDeckModal.vue"
import { useAuth } from "@/composables/useAuth"
import type {
  HeteronymItem,
  SenseDetail,
  WordDetail,
} from "@bindings/palabrario/pkg/models/index.js"

export interface HeteronymGroup {
  label: string
  items: HeteronymItem[]
}

const props = withDefaults(
  defineProps<{
    word: WordDetail
    heteronymGroups?: HeteronymGroup[]
    eyebrow?: string
    headingTag?: "h1" | "h2"
    footerLink?: "entry" | "dictionary"
    editable?: boolean
    canEditWord?: boolean
    canEditSenses?: boolean
  }>(),
  {
    eyebrow: "Word of the Day",
    headingTag: "h2",
    footerLink: "entry",
    editable: false,
    canEditWord: false,
    canEditSenses: false,
  },
)

const effectiveCanEditWord = computed(() => props.canEditWord || props.editable)
const effectiveCanEditSenses = computed(() => props.canEditSenses || props.editable)

const emit = defineEmits<{
  updated: []
}>()

const route = useRoute()
const router = useRouter()
const { isAuthenticated } = useAuth()

const selectedSense = ref<SenseDetail | null>(null)
const isAddModalOpen = ref(false)

const isReportModalOpen = ref(false)
const reportTarget = ref<{
  targetType: "WORD" | "SENSE"
  wordId: number | null
  senseId: number | null
  targetLabel: string
}>({
  targetType: "WORD",
  wordId: null,
  senseId: null,
  targetLabel: "",
})

const isEditWordOpen = ref(false)
const isEditSenseOpen = ref(false)
const editSenseMode = ref<"edit" | "create">("edit")
const senseToEdit = ref<SenseDetail | null>(null)

function handleOpenEditWord() {
  if (!effectiveCanEditWord.value) return
  isEditWordOpen.value = true
}

function handleOpenCreateSense() {
  if (!effectiveCanEditWord.value) return
  editSenseMode.value = "create"
  senseToEdit.value = null
  isEditSenseOpen.value = true
}

function handleOpenEditSense(sense: SenseDetail) {
  if (!effectiveCanEditSenses.value) return
  editSenseMode.value = "edit"
  senseToEdit.value = sense
  isEditSenseOpen.value = true
}

function handleEditorialSaved() {
  emit("updated")
}

function redirectToSignIn() {
  void router.push({ name: "sign-in", query: { redirect: route.fullPath } })
}

function handleAddToStudio(sense: SenseDetail) {
  if (!isAuthenticated.value) {
    redirectToSignIn()
    return
  }
  selectedSense.value = sense
  isAddModalOpen.value = true
}

function handleReportSense(sense: SenseDetail) {
  if (!isAuthenticated.value) {
    redirectToSignIn()
    return
  }
  reportTarget.value = {
    targetType: "SENSE",
    wordId: props.word.id_word,
    senseId: sense.id_sense,
    targetLabel: `${props.word.lemma} (${sense.region_name}) — ${sense.short_definition}`,
  }
  isReportModalOpen.value = true
}

function handleReportWord() {
  if (!isAuthenticated.value) {
    redirectToSignIn()
    return
  }
  reportTarget.value = {
    targetType: "WORD",
    wordId: props.word.id_word,
    senseId: null,
    targetLabel: `${props.word.lemma} (${props.word.part_of_speech})`,
  }
  isReportModalOpen.value = true
}

const groups = computed<HeteronymGroup[]>(() => {
  if (props.heteronymGroups && props.heteronymGroups.length > 0) {
    return props.heteronymGroups
  }
  if (props.word.heteronyms.length === 8) {
    return [
      { label: "For transportation", items: props.word.heteronyms.slice(0, 4) },
      { label: "For infancy", items: props.word.heteronyms.slice(4, 8) },
    ]
  }
  return [{ label: "Regional variants", items: props.word.heteronyms }]
})

function formatFrequency(frequency: string, regionName?: string): string {
  if (frequency === "EVERYDAY") {
    return regionName === "Chile" ? "Daily, family use" : "Daily colloquial use"
  }
  if (frequency === "COMMON") return "Common usage"
  if (frequency === "SLANG") return "Colloquial slang"
  if (frequency === "RARE") return "Rare or literary use"
  if (frequency === "ARCHAIC") return "Archaic use"
  return frequency
}
</script>

<template>
  <div class="w-full bg-ground border border-light p-6 sm:p-10">
    <!-- Header & Title -->
    <div class="flex items-center justify-between section-label">
      <span>{{ eyebrow }}</span>
      <span>Regional Lexicon</span>
    </div>

    <component :is="headingTag" class="text-5xl sm:text-6xl md:text-7xl font-black text-main leading-tight mt-2">
      {{ word.lemma }}
    </component>

    <div class="text-sm text-dull mt-6 mb-9">
      {{ word.part_of_speech }}
    </div>

    <!-- Editorial Blurb & Etymology -->
    <div class="grid grid-cols-1 md:grid-cols-12 md:gap-8 mb-10 pb-8 border-b border-light">
      <div class="md:col-span-4 mb-6 md:mb-0">
        <div class="section-label">
          Etymology
        </div>
        <p class="text-sm text-side leading-relaxed">
          {{ word.etymology }}
        </p>
      </div>
      <div class="md:col-span-8 flex flex-col gap-4">
        <p class="text-base sm:text-lg text-side leading-relaxed">
          {{ word.friendly_blurb }}
        </p>
        <div v-if="word.image_url" class="w-full max-w-md border border-light bg-white">
          <img
            :src="word.image_url"
            :alt="word.lemma"
            class="w-full max-h-64 object-cover block"
          />
        </div>
      </div>
    </div>

    <!-- Dialectal Senses Grid -->
    <div v-if="effectiveCanEditWord" class="flex items-center justify-between gap-4 mb-6">
      <div class="section-label !mb-0">Regional Senses</div>
      <button
        type="button"
        class="button-side button--small cursor-pointer"
        @click="handleOpenCreateSense"
      >
        + Add Sense
      </button>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 md:gap-9 gap-12 mb-10 pb-8 border-b border-light">
      <article
        v-for="(sense, index) in word.senses"
        :key="sense.id_sense"
        class="flex flex-col"
      >
        <!-- Badges Row -->
        <div class="flex items-center gap-2 mb-3">
          <span class="badge-side"> {{ sense.region_name }} </span>
          <span class="badge-main"> {{ sense.cefr_level }} </span>
        </div>

        <!-- Sense Numbering and Short Definition -->
        <h3 class="text-lg sm:text-xl font-bold text-main">
          {{ String(index + 1).padStart(2, "0") }} {{ sense.short_definition }}.
        </h3>

        <!-- Register / Frequency -->
        <div class="mb-6 text-xs text-dull">
          {{ formatFrequency(sense.usage_frequency, sense.region_name) }}
        </div>

        <!-- Detailed Definition & Cultural Note -->
        <p class="text-sm text-side leading-relaxed mb-4">
          {{ sense.cultural_note || sense.definition }}
        </p>

        <!-- Sense Illustration -->
        <div v-if="sense.image_url" class="mb-5 border border-light bg-white">
          <img
            :src="sense.image_url"
            :alt="`${word.lemma} — ${sense.short_definition}`"
            class="w-full max-h-56 object-cover block"
          />
        </div>

        <!-- Contextual Example -->
        <div v-for="example in sense.examples" :key="example.id_example" class="mt-auto mb-12">
          <blockquote class="border-l-2 border-main pl-3 text-sm italic text-side">
            «{{ example.sentence }}»
          </blockquote>
          <div v-if="example.source" class="text-xs text-dull mt-1.5 pl-3">
            — {{ example.source }}
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <button
            type="button"
            class="button-main button--small cursor-pointer"
            @click="handleAddToStudio(sense)"
          >
            Add to Studio
          </button>
          <button
            type="button"
            class="button-side button--small cursor-pointer"
            @click="handleReportSense(sense)"
          >
            Report Sense
          </button>
          <button
            v-if="effectiveCanEditSenses"
            type="button"
            class="button-side button--small cursor-pointer"
            @click="handleOpenEditSense(sense)"
          >
            Edit Sense
          </button>
        </div>
      </article>
    </div>

    <!-- Cross-Regional Equivalents (Heteronyms) -->
    <div class="mb-10">
      <div class="section-label text-main">
        Equivalencies in other countries
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-6">
        <div v-for="group in groups" :key="group.label">
          <div class="text-xs text-dull font-medium mb-2">
            {{ group.label }}
          </div>
          <div class="flex flex-wrap gap-2">
            <span
              v-for="item in group.items"
              :key="`${item.region_name}-${item.term}`"
              class="border border-light bg-white px-3 py-1 text-xs text-side"
            >
              {{ item.region_name }} · {{ item.term }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Action Footer -->
    <div class="flex flex-wrap items-center gap-4 pt-6 border-t border-light">
      <button type="button" class="button-side cursor-pointer" @click="handleReportWord">
        Report Word
      </button>
      <button
        v-if="effectiveCanEditWord"
        type="button"
        class="button-side cursor-pointer"
        @click="handleOpenEditWord"
      >
        Edit Word
      </button>
      <RouterLink
        v-if="footerLink === 'dictionary'"
        to="/dictionary"
        class="text-sm font-semibold text-main inline-flex items-center gap-1 hover:underline sm:ml-auto"
      >
        <span>←</span>
        <span>Back to Dictionary</span>
      </RouterLink>
      <RouterLink
        v-else
        :to="`/dictionary/word/${word.id_word}`"
        class="text-sm font-semibold text-main inline-flex items-center gap-1 hover:underline sm:ml-auto"
      >
        <span>See full entry</span>
        <span>→</span>
      </RouterLink>
    </div>

    <AddToDeckModal
      v-model:open="isAddModalOpen"
      :sense="selectedSense"
      :lemma="word.lemma"
    />

    <ReportContentDialog
      v-model:open="isReportModalOpen"
      :target-type="reportTarget.targetType"
      :word-id="reportTarget.wordId"
      :sense-id="reportTarget.senseId"
      :target-label="reportTarget.targetLabel"
    />

    <EditWordDialog
      v-if="effectiveCanEditWord"
      v-model:open="isEditWordOpen"
      :word="word"
      @saved="handleEditorialSaved"
    />

    <EditSenseDialog
      v-if="effectiveCanEditWord || effectiveCanEditSenses"
      v-model:open="isEditSenseOpen"
      :word-id="word.id_word"
      :mode="editSenseMode"
      :sense="senseToEdit"
      :total-senses="word.senses.length"
      @saved="handleEditorialSaved"
    />
  </div>
</template>
