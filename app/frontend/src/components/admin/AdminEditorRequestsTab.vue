<script setup lang="ts">
import { ref, watch } from "vue"
import { ExternalLink } from "lucide-vue-next"
import { api } from "@/api"
import AppDialog from "@/components/ui/AppDialog.vue"
import { type EditorRequest, RequestStatus } from "@bindings/palabrario/pkg/models/index.js"

type EditorRequestFilter = RequestStatus.RequestPending | RequestStatus.RequestApproved | RequestStatus.RequestRejected | ""

const statusFilter = ref<EditorRequestFilter>(RequestStatus.RequestPending)
const requests = ref<EditorRequest[]>([])
const isLoading = ref(true)
const errorMessage = ref<string | null>(null)
const noticeMessage = ref<string | null>(null)

const isResolveOpen = ref(false)
const activeRequest = ref<EditorRequest | null>(null)
const resolutionDecision = ref<RequestStatus.RequestApproved | RequestStatus.RequestRejected>(
  RequestStatus.RequestApproved,
)
const reviewNotes = ref("")
const isSubmitting = ref(false)
const resolveError = ref<string | null>(null)

let requestSeq = 0

const statusFilterOptions: Array<{ value: EditorRequestFilter; label: string }> = [
  { value: RequestStatus.RequestPending, label: "Pending" },
  { value: RequestStatus.RequestApproved, label: "Approved" },
  { value: RequestStatus.RequestRejected, label: "Rejected" },
  { value: "", label: "All" },
]

function formatStatus(status: RequestStatus | string): string {
  switch (status) {
    case RequestStatus.RequestPending:
      return "Pending"
    case RequestStatus.RequestApproved:
      return "Approved"
    case RequestStatus.RequestRejected:
      return "Rejected"
    default:
      return String(status)
  }
}

function formatDate(iso?: string | null): string {
  if (!iso) return ""
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) return ""
  return parsed.toLocaleDateString("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
  })
}

function isSafeUploadedMediaUrl(url?: string | null): boolean {
  if (!url) return false
  const trimmed = url.trim()
  const lower = trimmed.toLowerCase()
  if (
    !trimmed ||
    trimmed.startsWith("//") ||
    lower.includes("..") ||
    lower.includes("javascript:") ||
    lower.includes("data:")
  ) {
    return false
  }
  if (trimmed.startsWith("/uploads/")) {
    return true
  }
  try {
    const parsed = new URL(trimmed)
    return (
      (parsed.protocol === "https:" || parsed.protocol === "http:") &&
      parsed.pathname.startsWith("/uploads/")
    )
  } catch {
    return false
  }
}

function isSafeImageDataUrl(url?: string | null): boolean {
  if (!url) return false
  return /^data:image\/(png|jpeg|webp);base64,[a-z0-9+/=]+$/i.test(url.trim())
}

async function loadRequests() {
  const currentSeq = ++requestSeq
  isLoading.value = true
  errorMessage.value = null
  try {
    const items = await api.governance.listEditorRequests(statusFilter.value || undefined)
    if (currentSeq !== requestSeq) return
    requests.value = items ?? []
  } catch (err) {
    if (currentSeq !== requestSeq) return
    errorMessage.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to load editor promotion requests."
  } finally {
    if (currentSeq === requestSeq) {
      isLoading.value = false
    }
  }
}

watch(
  statusFilter,
  () => {
    void loadRequests()
  },
  { immediate: true },
)

function openResolveDialog(
  req: EditorRequest,
  decision: RequestStatus.RequestApproved | RequestStatus.RequestRejected,
) {
  activeRequest.value = req
  resolutionDecision.value = decision
  reviewNotes.value = ""
  resolveError.value = null
  isResolveOpen.value = true
}

async function submitResolution() {
  if (!activeRequest.value || isSubmitting.value) return
  isSubmitting.value = true
  resolveError.value = null
  try {
    const trimmedNotes = reviewNotes.value.trim()
    await api.governance.resolveEditorRequest(activeRequest.value.id_request, {
      status: resolutionDecision.value,
      review_notes: trimmedNotes ? trimmedNotes : null,
    })
    isResolveOpen.value = false
    const actionLabel =
      resolutionDecision.value === RequestStatus.RequestApproved ? "approved" : "rejected"
    noticeMessage.value = `Editor request for @${activeRequest.value.user_name} ${actionLabel}.`
    await loadRequests()
  } catch (err) {
    resolveError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to resolve this editor request."
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <div
      v-if="noticeMessage"
      class="border border-light bg-white px-4 py-3 flex items-center justify-between gap-4"
    >
      <p class="text-sm font-medium text-main">{{ noticeMessage }}</p>
      <button
        type="button"
        class="text-xs font-bold text-dull underline bg-transparent"
        @click="noticeMessage = null"
      >
        Dismiss
      </button>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <button
        v-for="option in statusFilterOptions"
        :key="option.value || 'all'"
        type="button"
        class="button--small"
        :class="statusFilter === option.value ? 'button-main' : 'button-side'"
        :aria-pressed="statusFilter === option.value"
        @click="statusFilter = option.value"
      >
        {{ option.label }}
      </button>
    </div>

    <div v-if="isLoading" class="grid grid-cols-1 gap-3">
      <div v-for="n in 3" :key="n" class="h-32 bg-light border border-light" />
    </div>

    <div
      v-else-if="errorMessage"
      role="alert"
      class="border border-main bg-white p-4 flex flex-col gap-3"
    >
      <p class="text-sm font-medium text-main">{{ errorMessage }}</p>
      <button type="button" class="button-side button--small w-fit" @click="loadRequests">
        Retry
      </button>
    </div>

    <div
      v-else-if="requests.length === 0"
      class="border border-light bg-white p-8 text-center flex flex-col items-center gap-2"
    >
      <p class="text-base font-bold text-main">No editor requests match this filter.</p>
      <p class="text-sm text-dull">
        Learner applications to become dictionary editors will appear here for review.
      </p>
    </div>

    <ul v-else class="flex flex-col gap-3">
      <li
        v-for="req in requests"
        :key="req.id_request"
        class="border border-light bg-white p-4 flex flex-col sm:flex-row sm:items-start justify-between gap-4"
      >
        <div class="flex flex-col gap-2 min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h2 class="text-lg font-black text-main">{{ req.user_full_name || req.user_name }}</h2>
            <span class="text-xs font-medium text-dull">@{{ req.user_name }}</span>
            <span class="badge-side">{{ formatStatus(req.status) }}</span>
          </div>

          <p class="text-xs text-dull">
            {{ req.user_email }} · {{ req.institution_name }}
            <span v-if="formatDate(req.created_at)"> · {{ formatDate(req.created_at) }}</span>
          </p>

          <p class="text-sm text-side break-words">{{ req.justification }}</p>

          <div
            v-if="isSafeUploadedMediaUrl(req.credentials_url)"
            class="pt-1 flex flex-col items-start gap-2"
          >
            <img
              :src="req.credentials_url!"
              alt="Uploaded credentials document"
              class="max-h-28 w-auto border border-light object-cover"
            />
            <a
              :href="req.credentials_url!"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-1.5 text-xs font-bold text-main underline"
            >
              <span>View credentials</span>
              <ExternalLink class="size-3.5" />
            </a>
          </div>
          <div v-else-if="isSafeImageDataUrl(req.credentials_url)" class="pt-1">
            <img
              :src="req.credentials_url!"
              alt="Uploaded credentials document"
              class="max-h-28 w-auto border border-light object-cover"
            />
          </div>

          <p v-if="req.review_notes" class="text-xs text-side border-l-2 border-light pl-3 mt-1">
            Review note: {{ req.review_notes }}
          </p>
        </div>

        <div
          v-if="req.status === RequestStatus.RequestPending"
          class="shrink-0 flex flex-wrap items-center gap-2"
        >
          <button
            type="button"
            class="button-main button--small"
            @click="openResolveDialog(req, RequestStatus.RequestApproved)"
          >
            Approve
          </button>
          <button
            type="button"
            class="button-side button--small"
            @click="openResolveDialog(req, RequestStatus.RequestRejected)"
          >
            Reject
          </button>
        </div>
      </li>
    </ul>

    <AppDialog
      v-model:open="isResolveOpen"
      :title="
        resolutionDecision === RequestStatus.RequestApproved
          ? 'Approve Editor Request'
          : 'Reject Editor Request'
      "
      description="Confirm your decision and add optional review notes."
      size="md"
    >
      <form v-if="activeRequest" class="flex flex-col gap-4" @submit.prevent="submitResolution">
        <div class="border border-light bg-ground p-3 flex flex-col gap-1">
          <p class="text-sm font-bold text-main">
            {{ activeRequest.user_full_name || activeRequest.user_name }} (@{{ activeRequest.user_name }})
          </p>
          <p class="text-xs text-dull">{{ activeRequest.institution_name }}</p>
          <p class="text-xs text-side mt-1">{{ activeRequest.justification }}</p>
        </div>

        <div class="flex flex-col gap-2">
          <label class="section-label !mb-0">Decision</label>
          <div class="flex flex-wrap gap-2">
            <button
              type="button"
              class="button--small"
              :class="resolutionDecision === RequestStatus.RequestApproved ? 'button-main' : 'button-side'"
              :aria-pressed="resolutionDecision === RequestStatus.RequestApproved"
              @click="resolutionDecision = RequestStatus.RequestApproved"
            >
              Approve
            </button>
            <button
              type="button"
              class="button--small"
              :class="resolutionDecision === RequestStatus.RequestRejected ? 'button-main' : 'button-side'"
              :aria-pressed="resolutionDecision === RequestStatus.RequestRejected"
              @click="resolutionDecision = RequestStatus.RequestRejected"
            >
              Reject
            </button>
          </div>
        </div>

        <div class="flex flex-col gap-2">
          <label for="editor-review-notes" class="section-label !mb-0">
            Review notes (optional)
          </label>
          <textarea
            id="editor-review-notes"
            v-model="reviewNotes"
            class="field !h-auto min-h-20 py-3 w-full"
            style="field-sizing: content"
            placeholder="Add context or feedback for this decision..."
          />
        </div>

        <div
          v-if="resolveError"
          role="alert"
          class="border border-main bg-ground p-3 text-sm font-medium text-main"
        >
          {{ resolveError }}
        </div>

        <div class="flex items-center justify-end gap-2 pt-2 border-t border-light">
          <button
            type="button"
            class="button-side button--small"
            :disabled="isSubmitting"
            @click="isResolveOpen = false"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="button-main button--small"
            :disabled="isSubmitting"
          >
            {{
              isSubmitting
                ? "Saving..."
                : resolutionDecision === RequestStatus.RequestApproved
                  ? "Confirm Approval"
                  : "Confirm Rejection"
            }}
          </button>
        </div>
      </form>
    </AppDialog>
  </div>
</template>
