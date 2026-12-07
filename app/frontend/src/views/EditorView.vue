<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "@/api"
import LexiconProposalForm from "@/components/editor/LexiconProposalForm.vue"
import ProposalReviewDialog from "@/components/editor/ProposalReviewDialog.vue"
import { useAuth } from "@/composables/useAuth"
import { REGIONS } from "@/data/regions"
import { deriveEditorialCapabilities } from "@/machines/editorialPolicy.machine"
import type { SenseQuorumItem } from "@bindings/palabrario/pkg/models/index.js"

type EditorTab = "queue" | "proposals" | "propose"
type ProposalStateFilter = "" | "DRAFT" | "PROPOSED" | "APPROVED" | "HIDDEN"

interface TabMeta {
  id: EditorTab
  num: string
  label: string
  subtitle: string
  count: number | null
}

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
      return "Draft (Private)"
    case "PROPOSED":
      return "Proposed"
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

function capabilitiesFor(item: SenseQuorumItem) {
  return deriveEditorialCapabilities({
    state: item.state,
    authorId: item.author_id,
    viewerId: currentUser.value?.id_user ?? null,
    viewerRole: currentUser.value?.role ?? null,
  })
}

function isOwnProposal(item: SenseQuorumItem): boolean {
  return capabilitiesFor(item).showSelfVoteNotice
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

const tabs = computed<TabMeta[]>(() => [
  {
    id: "queue",
    num: "01",
    label: "Review Queue",
    subtitle: "Quorum verification",
    count: queueItems.value.length,
  },
  {
    id: "proposals",
    num: "02",
    label: "My Proposals",
    subtitle: "Personal submissions",
    count: myProposals.value.length,
  },
  {
    id: "propose",
    num: "03",
    label: "Propose Entry",
    subtitle: "Lexicon authoring",
    count: null,
  },
])

const currentTab = computed(
  () => tabs.value.find((tab) => tab.id === activeTab.value) ?? tabs.value[0],
)

const stateFilterOptions: Array<{ value: ProposalStateFilter; label: string }> = [
  { value: "", label: "All" },
  { value: "DRAFT", label: "Draft" },
  { value: "PROPOSED", label: "Proposed" },
  { value: "APPROVED", label: "Approved" },
  { value: "HIDDEN", label: "Hidden" },
]
</script>

<template>
  <main class="max-w-6xl w-full mx-auto px-4 pt-6 pb-20">
    <!-- Mobile navigation -->
    <div class="lg:hidden mb-6 flex flex-col gap-3">
      <div
        class="overflow-x-auto flex gap-6 border-b border-light pb-0"
        role="tablist"
        aria-label="Editor workspace sections"
      >
        <button
          v-for="tab in tabs"
          :key="`mobile-${tab.id}`"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          class="shrink-0 flex flex-col items-start gap-0.5 pb-2.5 border-b-2 -mb-px bg-transparent rounded-none text-left transition-colors"
          :class="
            activeTab === tab.id
              ? 'border-main text-main font-bold'
              : 'border-transparent text-dull hover:text-main font-medium'
          "
          @click="activeTab = tab.id"
        >
          <span class="text-xs font-medium tabular-nums text-dull">{{ tab.num }}</span>
          <span class="text-sm whitespace-nowrap inline-flex items-center gap-1.5">
            <span>{{ tab.label }}</span>
            <span v-if="tab.count !== null" class="text-xs tabular-nums text-dull">
              ({{ tab.count }})
            </span>
          </span>
        </button>
      </div>
    </div>

    <div class="lg:grid lg:grid-cols-[220px_1fr] lg:gap-10 items-start">
      <!-- Desktop left rail -->
      <aside class="hidden lg:flex flex-col sticky top-6">
        <p class="text-xs font-bold text-dull tracking-wide mb-4">Editorial Navigation</p>

        <div
          class="flex flex-col border-t border-light"
          role="tablist"
          aria-label="Editor workspace sections"
          aria-orientation="vertical"
        >
          <button
            v-for="tab in tabs"
            :key="`desktop-${tab.id}`"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.id"
            class="w-full flex items-center justify-between gap-2 px-3 py-3 text-sm text-left border-b border-light rounded-none transition-colors"
            :class="
              activeTab === tab.id
                ? 'bg-white border-l-2 border-l-main font-bold text-main'
                : 'bg-transparent border-l-2 border-l-transparent text-[#525252] hover:text-main font-medium'
            "
            @click="activeTab = tab.id"
          >
            <span class="flex items-center gap-3 min-w-0">
              <span class="text-xs tabular-nums text-dull shrink-0">{{ tab.num }}</span>
              <span class="truncate">{{ tab.label }}</span>
            </span>
            <span v-if="tab.count !== null" class="text-xs tabular-nums text-dull shrink-0">
              ({{ tab.count }})
            </span>
          </button>
        </div>
      </aside>

      <!-- Main dossier column -->
      <div class="min-w-0 flex flex-col gap-6">
        <header class="pb-5 border-b border-light flex flex-col gap-2">
          <div class="flex flex-wrap items-center justify-between gap-2 text-xs font-bold text-dull">
            <span class="tabular-nums">{{ currentTab.num }} / {{ currentTab.label }}</span>
            <span>{{ currentTab.subtitle }}</span>
          </div>
          <div class="flex items-end justify-between gap-4">
            <h1 class="text-4xl sm:text-5xl font-black tracking-tight text-main leading-tight">
              Editor Workspace
            </h1>
            <span
              aria-hidden="true"
              class="text-4xl sm:text-5xl font-bold text-dull tabular-nums leading-none shrink-0"
            >
              {{ currentTab.num }}
            </span>
          </div>
        </header>

        <div
          v-if="submissionNotice"
          class="border border-light bg-white px-4 py-3 flex items-center justify-between gap-4 rounded-none"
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

        <!-- Tab 1: Review Queue -->
        <section v-if="activeTab === 'queue'" class="flex flex-col gap-6">
          <fieldset
            class="border-t-0 border-l-0 border-r-0 border-b border-light p-0 m-0 flex gap-5 overflow-x-auto"
            aria-label="Filter review queue by region"
          >
            <button
              type="button"
              class="bg-transparent rounded-none pb-2.5 -mb-px text-sm whitespace-nowrap transition-colors"
              :class="
                regionFilter === ''
                  ? 'border-b-2 border-main font-bold text-main'
                  : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
              "
              :aria-pressed="regionFilter === ''"
              @click="regionFilter = ''"
            >
              All regions
            </button>
            <button
              v-for="region in REGIONS"
              :key="region.code"
              type="button"
              class="bg-transparent rounded-none pb-2.5 -mb-px text-sm whitespace-nowrap transition-colors"
              :class="
                regionFilter === region.code
                  ? 'border-b-2 border-main font-bold text-main'
                  : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
              "
              :aria-pressed="regionFilter === region.code"
              @click="regionFilter = region.code"
            >
              {{ region.name }}
            </button>
          </fieldset>

          <div v-if="isLoadingQueue" class="grid grid-cols-1 gap-3">
            <div v-for="n in 3" :key="n" class="h-28 bg-light border border-light rounded-none" />
          </div>

          <div
            v-else-if="queueError"
            role="alert"
            class="border border-main bg-white p-8 flex flex-col gap-3 rounded-none"
          >
            <p class="text-sm font-medium text-main">{{ queueError }}</p>
            <button type="button" class="button-side button--small w-fit" @click="loadQueue">
              Retry
            </button>
          </div>

          <div
            v-else-if="queueItems.length === 0"
            class="border border-light bg-white p-8 text-center flex flex-col items-center gap-3 rounded-none"
          >
            <p class="text-base font-bold text-main">No pending proposals in this queue.</p>
            <p class="text-sm text-dull">
              Try clearing the region filter or propose a new entry for quorum review.
            </p>
            <button type="button" class="button-main button--small" @click="activeTab = 'propose'">
              Propose Entry
            </button>
          </div>

          <ul v-else class="bg-white border border-light divide-y divide-light rounded-none">
            <li
              v-for="item in queueItems"
              :key="item.id_sense"
              class="p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
            >
              <div class="flex flex-col gap-2 min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-xl font-black text-main">{{ item.lemma }}</h2>
                  <span class="badge-main">{{ formatCefrLabel(item.cefr_level) }}</span>
                  <span class="badge-side">{{ formatRegionName(item.region_code, item.region_name) }}</span>
                  <span class="badge-side">{{ formatFrequencyLabel(item.usage_frequency) }}</span>
                  <span v-if="isOwnProposal(item)" class="badge-side">Your proposal</span>
                </div>
                <p class="text-sm text-side break-words">{{ item.short_definition }}</p>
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
                  class="button-side button--small bg-white"
                  @click="openReview(item.id_sense)"
                >
                  Review →
                </button>
              </div>
            </li>
          </ul>
        </section>

        <!-- Tab 2: My Proposals -->
        <section v-else-if="activeTab === 'proposals'" class="flex flex-col gap-6">
          <fieldset
            class="border-t-0 border-l-0 border-r-0 border-b border-light p-0 m-0 flex gap-6 overflow-x-auto"
            aria-label="Filter your proposals by state"
          >
            <button
              v-for="option in stateFilterOptions"
              :key="option.value || 'all'"
              type="button"
              class="bg-transparent rounded-none pb-2.5 -mb-px text-sm whitespace-nowrap transition-colors"
              :class="
                stateFilter === option.value
                  ? 'border-b-2 border-main font-bold text-main'
                  : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
              "
              :aria-pressed="stateFilter === option.value"
              @click="stateFilter = option.value"
            >
              {{ option.label }}
            </button>
          </fieldset>

          <div v-if="isLoadingProposals" class="grid grid-cols-1 gap-3">
            <div v-for="n in 3" :key="n" class="h-24 bg-light border border-light rounded-none" />
          </div>

          <div
            v-else-if="proposalsError"
            role="alert"
            class="border border-main bg-white p-8 flex flex-col gap-3 rounded-none"
          >
            <p class="text-sm font-medium text-main">{{ proposalsError }}</p>
            <button type="button" class="button-side button--small w-fit" @click="loadMyProposals">
              Retry
            </button>
          </div>

          <div
            v-else-if="myProposals.length === 0"
            class="border border-light bg-white p-8 text-center flex flex-col items-center gap-3 rounded-none"
          >
            <p class="text-base font-bold text-main">No proposals match this filter.</p>
            <p class="text-sm text-dull">
              Draft, approved, and hidden entries you submit will appear here.
            </p>
            <button type="button" class="button-main button--small" @click="activeTab = 'propose'">
              Propose Entry
            </button>
          </div>

          <ul v-else class="bg-white border border-light divide-y divide-light rounded-none">
            <li
              v-for="item in myProposals"
              :key="item.id_sense"
              class="p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
            >
              <div class="flex flex-col gap-2 min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-xl font-black text-main">{{ item.lemma }}</h2>
                  <span class="badge-main">{{ formatCefrLabel(item.cefr_level) }}</span>
                  <span class="badge-side">{{ formatStateLabel(item.state) }}</span>
                  <span class="badge-side">{{ formatRegionName(item.region_code, item.region_name) }}</span>
                </div>
                <p class="text-sm text-side break-words">{{ item.short_definition }}</p>
                <p class="text-xs text-dull">{{ item.part_of_speech }}</p>
              </div>

              <div class="flex sm:flex-col items-center sm:items-end justify-between gap-3 shrink-0">
                <span class="text-xs font-bold text-main tabular-nums">
                  {{ item.approvals_count }} / {{ item.required_quorum || 3 }} approvals
                </span>
                <button
                  type="button"
                  class="button-side button--small bg-white"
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
      </div>
    </div>

    <ProposalReviewDialog
      v-model:open="isReviewOpen"
      :sense-id="selectedSenseId"
      @updated="handleProposalUpdated"
    />
  </main>
</template>
