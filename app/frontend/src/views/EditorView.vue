<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "@/api"
import LexiconProposalForm from "@/components/editor/LexiconProposalForm.vue"
import ProposalReviewDialog from "@/components/editor/ProposalReviewDialog.vue"
import { useAuth } from "@/composables/useAuth"
import { REGIONS } from "@/data/regions"
import type { SenseQuorumItem } from "@bindings/palabrario/pkg/models/index.js"

type EditorTab = "queue" | "proposals" | "propose"
type ProposalStateFilter = "" | "DRAFT" | "APPROVED" | "HIDDEN"

const { currentUser } = useAuth()

const activeTab = ref<EditorTab>("queue")
const regionFilter = ref<string>("")
const stateFilter = ref<ProposalStateFilter>("")

const queueItems = ref<SenseQuorumItem[]>([])
const isLoadingQueue = ref(true)
const queueError = ref<string | null>(null)

const myProposals = ref<SenseQuorumItem[]>([])
const isLoadingProposals = ref(true)
const proposalsError = ref<string | null>(null)

const submissionNotice = ref<string | null>(null)
const selectedSenseId = ref<number | null>(null)
const isReviewOpen = ref(false)

let queueRequestId = 0
let proposalsRequestId = 0

function formatRegionName(code?: string | null, fallbackName?: string | null): string {
  if (code) {
    const found = REGIONS.find((r) => r.code.toUpperCase() === code.toUpperCase())
    if (found) return found.name
  }
  return fallbackName?.trim() || "Pan-Hispanic"
}

function formatStateLabel(state: string): string {
  switch (state) {
    case "DRAFT":
      return "Draft"
    case "APPROVED":
      return "Approved"
    case "HIDDEN":
      return "Hidden"
    default:
      return state
  }
}

function formatFrequencyLabel(freq: string): string {
  switch (freq) {
    case "EVERYDAY":
      return "Everyday"
    case "COMMON":
      return "Common"
    case "RARE":
      return "Rare"
    case "SLANG":
      return "Slang"
    case "ARCHAIC":
      return "Archaic"
    default:
      return freq
  }
}

function formatCefrLabel(cefr: string): string {
  return cefr === "NATIVO" ? "Native" : cefr
}

function isOwnProposal(item: SenseQuorumItem): boolean {
  return Boolean(currentUser.value && item.author_id === currentUser.value.id_user)
}

async function loadQueue() {
  const requestId = ++queueRequestId
  isLoadingQueue.value = true
  queueError.value = null
  try {
    const items = await api.curation.listPendingQueue(regionFilter.value || undefined)
    if (requestId !== queueRequestId) return
    queueItems.value = items ?? []
  } catch (err) {
    if (requestId !== queueRequestId) return
    queueError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to load the editorial review queue."
  } finally {
    if (requestId === queueRequestId) {
      isLoadingQueue.value = false
    }
  }
}

async function loadMyProposals() {
  const requestId = ++proposalsRequestId
  isLoadingProposals.value = true
  proposalsError.value = null
  try {
    const items = await api.curation.listMyProposals(stateFilter.value || undefined)
    if (requestId !== proposalsRequestId) return
    myProposals.value = items ?? []
  } catch (err) {
    if (requestId !== proposalsRequestId) return
    proposalsError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to load your proposals."
  } finally {
    if (requestId === proposalsRequestId) {
      isLoadingProposals.value = false
    }
  }
}

watch(
  regionFilter,
  () => {
    void loadQueue()
  },
  { immediate: true },
)

watch(
  stateFilter,
  () => {
    void loadMyProposals()
  },
  { immediate: true },
)

function openReview(senseId: number) {
  selectedSenseId.value = senseId
  isReviewOpen.value = true
}

function handleProposalUpdated() {
  void loadQueue()
  void loadMyProposals()
}

function handleProposalSubmitted(message: string) {
  submissionNotice.value = message
  activeTab.value = "proposals"
  stateFilter.value = ""
  void loadQueue()
  void loadMyProposals()
}

const tabs = computed(() => [
  { id: "queue" as const, label: "Review Queue", count: queueItems.value.length },
  { id: "proposals" as const, label: "My Proposals", count: myProposals.value.length },
  { id: "propose" as const, label: "Propose Entry", count: null },
])

const stateFilterOptions: Array<{ value: ProposalStateFilter; label: string }> = [
  { value: "", label: "All" },
  { value: "DRAFT", label: "Draft" },
  { value: "APPROVED", label: "Approved" },
  { value: "HIDDEN", label: "Hidden" },
]
</script>

<template>
  <main class="max-w-6xl w-full mx-auto px-4 pb-16 flex flex-col gap-6">
    <header class="pt-4 pb-6 border-b border-light flex flex-col gap-2">
      <p class="section-label !mb-0">Editorial governance</p>
      <h1 class="text-3xl sm:text-4xl font-black tracking-tight text-main">
        Editor Workspace
      </h1>
      <p class="text-sm text-side max-w-2xl">
        Review pending dialect proposals by quorum, track your own submissions, and author new Pan-Hispanic entries.
      </p>
    </header>

    <div
      v-if="submissionNotice"
      class="border border-light bg-white px-4 py-3 flex items-center justify-between gap-4"
    >
      <p class="text-sm font-medium text-main">{{ submissionNotice }}</p>
      <button
        type="button"
        class="text-xs font-bold text-dull underline bg-transparent"
        @click="submissionNotice = null"
      >
        Dismiss
      </button>
    </div>

    <div class="flex flex-wrap gap-2 border-b border-light pb-4" role="tablist" aria-label="Editor workspace sections">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        type="button"
        role="tab"
        :aria-selected="activeTab === tab.id"
        class="button--small gap-2"
        :class="activeTab === tab.id ? 'button-main' : 'button-side'"
        @click="activeTab = tab.id"
      >
        <span>{{ tab.label }}</span>
        <span v-if="tab.count !== null" class="tabular-nums opacity-80">({{ tab.count }})</span>
      </button>
    </div>

    <!-- Tab 1: Review Queue -->
    <section v-if="activeTab === 'queue'" class="flex flex-col gap-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="button--small"
            :class="regionFilter === '' ? 'button-main' : 'button-side'"
            :aria-pressed="regionFilter === ''"
            @click="regionFilter = ''"
          >
            All regions
          </button>
          <button
            v-for="region in REGIONS"
            :key="region.code"
            type="button"
            class="button--small"
            :class="regionFilter === region.code ? 'button-main' : 'button-side'"
            :aria-pressed="regionFilter === region.code"
            @click="regionFilter = region.code"
          >
            {{ region.name }}
          </button>
        </div>
      </div>

      <div v-if="isLoadingQueue" class="grid grid-cols-1 gap-3">
        <div v-for="n in 3" :key="n" class="h-28 bg-light border border-light" />
      </div>

      <div
        v-else-if="queueError"
        role="alert"
        class="border border-main bg-white p-4 flex flex-col gap-3"
      >
        <p class="text-sm font-medium text-main">{{ queueError }}</p>
        <button type="button" class="button-side button--small w-fit" @click="loadQueue">
          Retry
        </button>
      </div>

      <div
        v-else-if="queueItems.length === 0"
        class="border border-light bg-white p-8 text-center flex flex-col items-center gap-3"
      >
        <p class="text-base font-bold text-main">No pending proposals in this queue.</p>
        <p class="text-sm text-dull">
          Try clearing the region filter or propose a new entry for quorum review.
        </p>
        <button type="button" class="button-main button--small" @click="activeTab = 'propose'">
          Propose Entry
        </button>
      </div>

      <ul v-else class="flex flex-col gap-3">
        <li
          v-for="item in queueItems"
          :key="item.id_sense"
          class="border border-light bg-white p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
        >
          <div class="flex flex-col gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-xl font-black text-main">{{ item.lemma }}</h2>
              <span class="badge-main">{{ formatCefrLabel(item.cefr_level) }}</span>
              <span class="badge-side">{{ formatRegionName(item.region_code, item.region_name) }}</span>
              <span class="badge-side">{{ formatFrequencyLabel(item.usage_frequency) }}</span>
              <span v-if="isOwnProposal(item)" class="badge-side">Your proposal</span>
            </div>
            <p class="text-sm text-side">{{ item.short_definition }}</p>
            <p class="text-xs text-dull">
              {{ item.part_of_speech }} · Author: @{{ item.author_user_name }}
            </p>
          </div>

          <div class="flex sm:flex-col items-center sm:items-end justify-between gap-3 shrink-0">
            <span class="text-xs font-bold text-main tabular-nums">
              {{ item.approvals_count }} / {{ item.required_quorum || 3 }} approvals
            </span>
            <button
              type="button"
              class="button-side button--small"
              @click="openReview(item.id_sense)"
            >
              Review →
            </button>
          </div>
        </li>
      </ul>
    </section>

    <!-- Tab 2: My Proposals -->
    <section v-else-if="activeTab === 'proposals'" class="flex flex-col gap-4">
      <div class="flex flex-wrap items-center gap-2">
        <button
          v-for="option in stateFilterOptions"
          :key="option.value || 'all'"
          type="button"
          class="button--small"
          :class="stateFilter === option.value ? 'button-main' : 'button-side'"
          :aria-pressed="stateFilter === option.value"
          @click="stateFilter = option.value"
        >
          {{ option.label }}
        </button>
      </div>

      <div v-if="isLoadingProposals" class="grid grid-cols-1 gap-3">
        <div v-for="n in 3" :key="n" class="h-24 bg-light border border-light" />
      </div>

      <div
        v-else-if="proposalsError"
        role="alert"
        class="border border-main bg-white p-4 flex flex-col gap-3"
      >
        <p class="text-sm font-medium text-main">{{ proposalsError }}</p>
        <button type="button" class="button-side button--small w-fit" @click="loadMyProposals">
          Retry
        </button>
      </div>

      <div
        v-else-if="myProposals.length === 0"
        class="border border-light bg-white p-8 text-center flex flex-col items-center gap-3"
      >
        <p class="text-base font-bold text-main">No proposals match this filter.</p>
        <p class="text-sm text-dull">
          Draft, approved, and hidden entries you submit will appear here.
        </p>
        <button type="button" class="button-main button--small" @click="activeTab = 'propose'">
          Propose Entry
        </button>
      </div>

      <ul v-else class="flex flex-col gap-3">
        <li
          v-for="item in myProposals"
          :key="item.id_sense"
          class="border border-light bg-white p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
        >
          <div class="flex flex-col gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-xl font-black text-main">{{ item.lemma }}</h2>
              <span class="badge-main">{{ formatCefrLabel(item.cefr_level) }}</span>
              <span class="badge-side">{{ formatStateLabel(item.state) }}</span>
              <span class="badge-side">{{ formatRegionName(item.region_code, item.region_name) }}</span>
            </div>
            <p class="text-sm text-side">{{ item.short_definition }}</p>
            <p class="text-xs text-dull">{{ item.part_of_speech }}</p>
          </div>

          <div class="flex sm:flex-col items-center sm:items-end justify-between gap-3 shrink-0">
            <span class="text-xs font-bold text-main tabular-nums">
              {{ item.approvals_count }} / {{ item.required_quorum || 3 }} approvals
            </span>
            <button
              type="button"
              class="button-side button--small"
              @click="openReview(item.id_sense)"
            >
              Inspect →
            </button>
          </div>
        </li>
      </ul>
    </section>

    <!-- Tab 3: Propose Entry -->
    <section v-else>
      <LexiconProposalForm @submitted="handleProposalSubmitted" />
    </section>

    <ProposalReviewDialog
      v-model:open="isReviewOpen"
      :sense-id="selectedSenseId"
      @updated="handleProposalUpdated"
    />
  </main>
</template>
