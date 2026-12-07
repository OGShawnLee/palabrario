<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { RouterLink } from "vue-router"
import { api } from "@/api"
import EditSenseDialog from "@/components/dictionary/EditSenseDialog.vue"
import AppDialog from "@/components/ui/AppDialog.vue"
import FormField from "@/components/FormField.vue"
import { useAsyncResource } from "@/composables/useAsyncResource"
import { useAuth } from "@/composables/useAuth"
import { REGIONS } from "@/data/regions"
import { deriveEditorialCapabilities } from "@/machines/editorialPolicy.machine"
import {
  ReviewDecision,
  type SenseQuorumDetail,
} from "@bindings/palabrario/pkg/models/index.js"

const open = defineModel<boolean>("open", { default: false })

const props = defineProps<{
  senseId: number | null
}>()

const emit = defineEmits<{
  updated: []
}>()

const { currentUser } = useAuth()

const {
  data: detail,
  error: loadError,
  isInitialLoading: isLoading,
  load: loadProposalResource,
  reset: resetProposal,
} = useAsyncResource<SenseQuorumDetail>()

const selectedDecision = ref<ReviewDecision>(ReviewDecision.DecisionApprove)
const feedbackNotes = ref("")
const isSubmittingVote = ref(false)
const voteError = ref<string | null>(null)

const overrideState = ref<"APPROVED" | "HIDDEN">("APPROVED")
const overrideReason = ref("")
const isSubmittingOverride = ref(false)
const overrideError = ref<string | null>(null)

const isSubmittingLifecycle = ref(false)
const lifecycleError = ref<string | null>(null)
const confirmWithdrawOpen = ref(false)
const isEditSenseOpen = ref(false)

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

function formatDecisionLabel(decision: ReviewDecision | string): string {
  switch (decision) {
    case ReviewDecision.DecisionApprove:
      return "Approve"
    case ReviewDecision.DecisionRequestChanges:
      return "Request changes"
    case ReviewDecision.DecisionReject:
      return "Reject"
    default:
      return String(decision)
  }
}

function formatDate(iso: string): string {
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) return iso
  return parsed.toLocaleDateString("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  })
}

const policy = computed(() => {
  if (!detail.value) return null
  return deriveEditorialCapabilities({
    state: detail.value.proposal.state,
    authorId: detail.value.proposal.author_id,
    viewerId: currentUser.value?.id_user ?? null,
    viewerRole: currentUser.value?.role ?? null,
  })
})

const requiresNotes = computed(
  () => selectedDecision.value !== ReviewDecision.DecisionApprove,
)

const canSubmitVote = computed(() => {
  if (!detail.value || !policy.value?.canVote || isSubmittingVote.value) return false
  if (requiresNotes.value && feedbackNotes.value.trim().length === 0) return false
  return true
})

const requiredQuorum = computed(() => detail.value?.proposal.required_quorum || 3)

async function loadProposal() {
  if (!props.senseId) {
    resetProposal()
    return
  }
  const senseId = props.senseId
  voteError.value = null
  overrideError.value = null
  lifecycleError.value = null
  confirmWithdrawOpen.value = false

  const preserveData = detail.value?.proposal.id_sense === senseId
  const result = await loadProposalResource(
    () => api.curation.getProposalDetail(senseId),
    { preserveData, fallbackError: "Unable to load proposal details." },
  )
  if (result) {
    overrideState.value = result.proposal.state === "APPROVED" ? "HIDDEN" : "APPROVED"
  }
}

watch(
  [open, () => props.senseId],
  ([isOpen, id]) => {
    if (isOpen && id !== null) {
      selectedDecision.value = ReviewDecision.DecisionApprove
      feedbackNotes.value = ""
      overrideReason.value = ""
      void loadProposal()
    }
  },
  { immediate: true },
)

async function submitVote() {
  if (!detail.value || !canSubmitVote.value) return
  voteError.value = null
  isSubmittingVote.value = true
  try {
    const trimmedNotes = feedbackNotes.value.trim()
    const updated = await api.curation.submitVote(detail.value.proposal.id_sense, {
      decision: selectedDecision.value,
      feedback_notes: trimmedNotes || null,
    })
    detail.value = updated
    feedbackNotes.value = ""
    emit("updated")
  } catch (err) {
    voteError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to submit your review vote."
  } finally {
    isSubmittingVote.value = false
  }
}

async function submitOverride() {
  if (!detail.value || !policy.value?.canAdminOverride || isSubmittingOverride.value) return
  overrideError.value = null
  isSubmittingOverride.value = true
  try {
    const trimmedReason = overrideReason.value.trim()
    await api.curation.adminOverrideState(detail.value.proposal.id_sense, {
      state: overrideState.value,
      reason: trimmedReason || null,
    })
    overrideReason.value = ""
    await loadProposal()
    emit("updated")
  } catch (err) {
    overrideError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to apply administrative override."
  } finally {
    isSubmittingOverride.value = false
  }
}

async function handleSubmitForReview() {
  if (!detail.value || !policy.value?.canSubmitForReview || isSubmittingLifecycle.value) return
  lifecycleError.value = null
  isSubmittingLifecycle.value = true
  try {
    detail.value = await api.curation.submitProposal(detail.value.proposal.id_sense)
    emit("updated")
  } catch (err) {
    lifecycleError.value =
      err instanceof Error && err.message ? err.message : "Unable to submit draft for review."
  } finally {
    isSubmittingLifecycle.value = false
  }
}

async function handlePublishDirectly() {
  if (!detail.value || !policy.value?.canPublishDirectly || isSubmittingLifecycle.value) return
  lifecycleError.value = null
  isSubmittingLifecycle.value = true
  try {
    await api.curation.adminOverrideState(detail.value.proposal.id_sense, {
      state: "APPROVED",
      reason: null,
    })
    await loadProposal()
    emit("updated")
  } catch (err) {
    lifecycleError.value =
      err instanceof Error && err.message ? err.message : "Unable to publish draft."
  } finally {
    isSubmittingLifecycle.value = false
  }
}

async function handleWithdrawToDraft() {
  if (!detail.value || !policy.value?.canWithdrawToDraft || isSubmittingLifecycle.value) return
  lifecycleError.value = null
  isSubmittingLifecycle.value = true
  try {
    detail.value = await api.curation.withdrawProposal(detail.value.proposal.id_sense)
    confirmWithdrawOpen.value = false
    emit("updated")
  } catch (err) {
    lifecycleError.value =
      err instanceof Error && err.message ? err.message : "Unable to withdraw proposal."
  } finally {
    isSubmittingLifecycle.value = false
  }
}

async function handleEditSaved() {
  await loadProposal()
  emit("updated")
}
</script>

<template>
  <AppDialog
    v-model:open="open"
    :title="detail ? `Review: ${detail.proposal.lemma}` : 'Proposal Review'"
    description="Inspect proposal details, quorum progress, and submit an editorial ruling."
    size="lg"
  >
    <div v-if="isLoading" class="flex flex-col gap-4 py-4">
      <div class="h-6 w-40 bg-light" />
      <div class="h-24 w-full bg-light" />
      <div class="h-32 w-full bg-light" />
    </div>

    <div
      v-else-if="loadError && !detail"
      role="alert"
      class="border border-main bg-white p-4 flex flex-col gap-3"
    >
      <p class="text-sm font-medium text-main">{{ loadError }}</p>
      <button type="button" class="button-side button--small w-fit" @click="loadProposal">
        Retry
      </button>
    </div>

    <div v-else-if="!detail" class="border border-light bg-ground p-6 text-sm text-dull">
      This proposal could not be found.
    </div>

    <div v-else class="flex flex-col gap-6">
      <section class="border border-light bg-ground p-4 flex flex-col gap-4">
        <div class="flex flex-col gap-3">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="flex flex-wrap items-center gap-2.5">
              <h3 class="text-2xl font-black tracking-tight text-main">
                {{ detail.proposal.lemma }}
              </h3>
              <span class="badge-side">{{ formatStateLabel(detail.proposal.state) }}</span>
            </div>

            <div
              v-if="policy?.showQuorumBar"
              class="flex flex-col items-start sm:items-end gap-1.5 min-w-36"
            >
              <span class="text-xs font-bold text-main tabular-nums">
                Quorum {{ detail.proposal.approvals_count }} / {{ requiredQuorum }}
              </span>
              <div class="grid grid-cols-3 gap-1 w-36" aria-hidden="true">
                <span
                  v-for="slot in requiredQuorum"
                  :key="slot"
                  class="h-1.5"
                  :class="slot <= detail.proposal.approvals_count ? 'bg-main' : 'bg-light'"
                />
              </div>
            </div>
          </div>

          <div class="flex flex-col gap-1 text-xs text-dull">
            <div class="flex flex-wrap items-center gap-x-1.5 gap-y-1">
              <span>{{ detail.proposal.part_of_speech }}</span>
              <span aria-hidden="true">·</span>
              <span>{{ formatRegionName(detail.proposal.region_code, detail.proposal.region_name) }}</span>
              <span aria-hidden="true">·</span>
              <span class="font-bold text-main">{{ formatCefrLabel(detail.proposal.cefr_level) }}</span>
              <span aria-hidden="true">·</span>
              <span>{{ formatFrequencyLabel(detail.proposal.usage_frequency) }}</span>
              <span v-if="detail.proposal.is_taboo_or_vulgar" class="badge-side ml-1">
                Taboo or vulgar
              </span>
            </div>
            <p>
              Proposed by
              <span class="font-bold text-main">{{ detail.proposal.author_full_name }}</span>
              (@{{ detail.proposal.author_user_name }}) ·
              {{ formatDate(detail.proposal.created_at) }}
            </p>
          </div>
        </div>

        <div class="border-t border-light pt-3 flex flex-col gap-2">
          <p class="text-base font-bold text-main">{{ detail.proposal.short_definition }}</p>
          <p class="text-sm text-side leading-relaxed whitespace-pre-line">
            {{ detail.proposal.definition }}
          </p>
        </div>

        <div v-if="detail.proposal.cultural_note" class="border-t border-light pt-3">
          <p class="section-label !mb-1">Cultural note</p>
          <p class="text-sm text-side leading-relaxed whitespace-pre-line">
            {{ detail.proposal.cultural_note }}
          </p>
        </div>

        <div v-if="detail.proposal.image_url" class="border-t border-light pt-3">
          <p class="section-label !mb-2">Attached media</p>
          <img
            :src="detail.proposal.image_url"
            :alt="detail.proposal.lemma"
            class="max-h-48 w-auto border border-light object-cover"
          />
        </div>
      </section>

      <section class="flex flex-col gap-2">
        <h4 class="section-label !mb-0">Examples ({{ detail.examples.length }})</h4>
        <div
          v-if="detail.examples.length === 0"
          class="border border-light bg-ground p-3 text-sm text-dull"
        >
          No contextual examples attached yet.
        </div>
        <ul v-else class="border border-light divide-y divide-light">
          <li
            v-for="example in detail.examples"
            :key="example.id_example"
            class="p-3 bg-white flex flex-col gap-1"
          >
            <p class="text-sm text-main">“{{ example.sentence }}”</p>
            <p v-if="example.source" class="text-xs text-dull">{{ example.source }}</p>
          </li>
        </ul>
      </section>

      <section class="flex flex-col gap-2">
        <h4 class="section-label !mb-0">Quorum vote history ({{ detail.votes.length }})</h4>
        <div
          v-if="detail.votes.length === 0"
          class="border border-light bg-ground p-3 text-sm text-dull"
        >
          No editorial votes recorded yet.
        </div>
        <ul v-else class="border border-light divide-y divide-light">
          <li
            v-for="vote in detail.votes"
            :key="`${vote.id_sense}-${vote.id_editor}`"
            class="p-3 bg-white flex flex-col gap-1.5"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2 text-xs">
                <span class="font-bold text-main">{{ vote.editor_full_name }}</span>
                <span class="text-dull">@{{ vote.editor_user_name }}</span>
                <span class="badge-side">{{ formatRegionName(vote.editor_dialect) }}</span>
              </div>
              <div class="flex items-center gap-2">
                <span class="badge-main">{{ formatDecisionLabel(vote.decision) }}</span>
                <span class="text-xs text-dull">{{ formatDate(vote.approved_at) }}</span>
              </div>
            </div>
            <p v-if="vote.feedback_notes" class="text-sm text-side whitespace-pre-line">
              {{ vote.feedback_notes }}
            </p>
          </li>
        </ul>
      </section>

      <!-- Author actions on private DRAFT -->
      <section
        v-if="policy?.canSubmitForReview"
        class="border border-light bg-white p-4 flex flex-col gap-3 rounded-none"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h4 class="section-label !mb-0">Draft actions</h4>
            <p class="text-xs text-dull">
              This draft is strictly private until you submit it for peer review.
            </p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <button
              v-if="policy?.canEditInReviewModal"
              type="button"
              class="button-side button--small cursor-pointer"
              :disabled="isSubmittingLifecycle"
              @click="isEditSenseOpen = true"
            >
              Edit Draft
            </button>
            <button
              type="button"
              class="button-main button--small cursor-pointer"
              :disabled="isSubmittingLifecycle"
              @click="handleSubmitForReview"
            >
              {{ isSubmittingLifecycle ? "Submitting..." : "Submit for Review" }}
            </button>
            <button
              v-if="policy?.canPublishDirectly"
              type="button"
              class="button-side button--small cursor-pointer"
              :disabled="isSubmittingLifecycle"
              @click="handlePublishDirectly"
            >
              Publish Directly
            </button>
          </div>
        </div>
        <div
          v-if="lifecycleError"
          role="alert"
          class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main"
        >
          {{ lifecycleError }}
        </div>
      </section>

      <!-- Author actions on PROPOSED (Withdraw to Draft) -->
      <section
        v-else-if="policy?.showSelfVoteNotice && policy?.canWithdrawToDraft"
        class="border border-light bg-ground p-4 flex flex-col gap-3 rounded-none"
      >
        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-sm text-side">
            You cannot vote on your own proposal. Withdraw it to draft if you need to revise it.
          </p>
          <button
            v-if="!confirmWithdrawOpen"
            type="button"
            class="button-side button--small bg-white cursor-pointer shrink-0"
            :disabled="isSubmittingLifecycle"
            @click="confirmWithdrawOpen = true"
          >
            Withdraw to Draft
          </button>
        </div>

        <div
          v-if="confirmWithdrawOpen"
          class="border border-main bg-white p-3 flex flex-col gap-3"
        >
          <p class="text-xs text-side">
            Withdrawing resets prior peer approvals (0 / {{ requiredQuorum }}) so reviewers always
            approve the revised text. Existing feedback notes stay visible for reference.
          </p>
          <div class="flex items-center justify-end gap-2">
            <button
              type="button"
              class="button-side button--small cursor-pointer"
              :disabled="isSubmittingLifecycle"
              @click="confirmWithdrawOpen = false"
            >
              Cancel
            </button>
            <button
              type="button"
              class="button-main button--small cursor-pointer"
              :disabled="isSubmittingLifecycle"
              @click="handleWithdrawToDraft"
            >
              {{ isSubmittingLifecycle ? "Withdrawing..." : "Confirm Withdraw" }}
            </button>
          </div>
        </div>

        <div
          v-if="lifecycleError"
          role="alert"
          class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
        >
          {{ lifecycleError }}
        </div>
      </section>

      <section
        v-else-if="policy?.showPublishedLink && !policy?.canAdminOverride"
        class="border border-light bg-ground p-4 flex flex-wrap items-center justify-between gap-3"
      >
        <p class="text-sm text-side">This sense is published in the dictionary.</p>
        <RouterLink
          :to="`/dictionary/word/${detail.proposal.id_word}`"
          class="button-side button--small bg-white inline-flex items-center no-underline shrink-0"
          @click="open = false"
        >
          View Published Entry →
        </RouterLink>
      </section>

      <section
        v-else-if="policy?.showSelfVoteNotice"
        class="border border-light bg-ground p-4 text-sm text-side"
      >
        You cannot vote on your own proposal.
      </section>

      <section
        v-else-if="policy?.canVote"
        class="border border-light bg-white p-4 flex flex-col gap-4"
      >
        <h4 class="section-label !mb-0">Cast editorial vote</h4>
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
          <button
            v-for="option in [
              { value: ReviewDecision.DecisionApprove, label: 'Approve' },
              { value: ReviewDecision.DecisionRequestChanges, label: 'Request changes' },
              { value: ReviewDecision.DecisionReject, label: 'Reject' },
            ]"
            :key="option.value"
            type="button"
            class="button--small"
            :class="selectedDecision === option.value ? 'button-main' : 'button-side'"
            :aria-pressed="selectedDecision === option.value"
            @click="selectedDecision = option.value"
          >
            {{ option.label }}
          </button>
        </div>

        <FormField
          field-id="vote-feedback-notes"
          :label="requiresNotes ? 'Feedback notes (required)' : 'Feedback notes (optional)'"
          :hint="
            requiresNotes
              ? 'Explain what should be revised or why this proposal is rejected.'
              : 'Optional philological notes for the author.'
          "
        >
          <textarea
            id="vote-feedback-notes"
            v-model="feedbackNotes"
            rows="2"
            :aria-label="requiresNotes ? 'Feedback notes (required)' : 'Feedback notes (optional)'"
            placeholder="Write constructive editorial feedback..."
            class="field !h-auto min-h-20 py-3 w-full resize-none auto-grow-textarea"
          />
        </FormField>

        <div
          v-if="voteError"
          role="alert"
          class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
        >
          {{ voteError }}
        </div>

        <div class="flex justify-end">
          <button
            type="button"
            class="button-main"
            :disabled="!canSubmitVote"
            @click="submitVote"
          >
            {{ isSubmittingVote ? "Submitting vote..." : "Submit Vote" }}
          </button>
        </div>
      </section>

      <section
        v-if="policy?.canAdminOverride && detail.proposal.state !== 'DRAFT'"
        class="border border-light bg-ground p-4 flex flex-col gap-4"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h4 class="section-label !mb-0">Admin override</h4>
            <span class="text-xs text-dull">
              {{
                policy?.showPublishedLink
                  ? 'Direct state transition'
                  : 'Direct state transition &amp; editing'
              }}
            </span>
          </div>
          <RouterLink
            v-if="policy?.showPublishedLink"
            :to="`/dictionary/word/${detail.proposal.id_word}`"
            class="button-side button--small bg-white inline-flex items-center no-underline"
            @click="open = false"
          >
            View Published Entry →
          </RouterLink>
          <button
            v-else-if="policy?.canEditInReviewModal"
            type="button"
            class="button-side button--small bg-white cursor-pointer"
            @click="isEditSenseOpen = true"
          >
            Edit Proposal
          </button>
        </div>

        <div class="grid grid-cols-2 gap-2">
          <button
            type="button"
            class="button--small"
            :class="overrideState === 'APPROVED' ? 'button-main' : 'button-side'"
            :aria-pressed="overrideState === 'APPROVED'"
            @click="overrideState = 'APPROVED'"
          >
            Approve
          </button>
          <button
            type="button"
            class="button--small"
            :class="overrideState === 'HIDDEN' ? 'button-main' : 'button-side'"
            :aria-pressed="overrideState === 'HIDDEN'"
            @click="overrideState = 'HIDDEN'"
          >
            Hide
          </button>
        </div>

        <FormField field-id="admin-override-reason" label="Audit reason (optional)">
          <textarea
            id="admin-override-reason"
            v-model="overrideReason"
            rows="2"
            aria-label="Audit reason (optional)"
            placeholder="Record why an administrative override was applied..."
            class="field !h-auto min-h-20 py-3 w-full resize-none auto-grow-textarea"
          />
        </FormField>

        <div
          v-if="overrideError"
          role="alert"
          class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
        >
          {{ overrideError }}
        </div>

        <div class="flex justify-end">
          <button
            type="button"
            class="button-side"
            :disabled="isSubmittingOverride"
            @click="submitOverride"
          >
            {{ isSubmittingOverride ? "Applying..." : "Apply Override" }}
          </button>
        </div>
      </section>
    </div>
  </AppDialog>

  <EditSenseDialog
    v-if="detail"
    v-model:open="isEditSenseOpen"
    :word-id="detail.proposal.id_word"
    mode="edit"
    :proposal="detail"
    :allow-delete="false"
    @saved="handleEditSaved"
  />
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
