<script setup lang="ts">
import { ref, watch } from "vue"
import { Check, ExternalLink, FileText } from "lucide-vue-next"
import { api } from "@/api"
import { type EditorRequest, RequestStatus } from "@bindings/palabrario/pkg/models/index.js"

type EditorRequestFilter =
  | RequestStatus.RequestPending
  | RequestStatus.RequestApproved
  | RequestStatus.RequestRejected
  | ""

const statusFilter = ref<EditorRequestFilter>(RequestStatus.RequestPending)
const requests = ref<EditorRequest[]>([])
const isLoading = ref(true)
const errorMessage = ref<string | null>(null)
const noticeMessage = ref<string | null>(null)

const notesByRequestId = ref<Record<string, string>>({})
const resolvingId = ref<string | null>(null)
const resolveErrorById = ref<Record<string, string>>({})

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
      return "Pending review"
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

async function resolveRequest(
  req: EditorRequest,
  decision: RequestStatus.RequestApproved | RequestStatus.RequestRejected,
) {
  if (resolvingId.value) return
  resolvingId.value = req.id_request
  delete resolveErrorById.value[req.id_request]
  noticeMessage.value = null

  try {
    const rawNotes = notesByRequestId.value[req.id_request] ?? ""
    const trimmedNotes = rawNotes.trim()
    await api.governance.resolveEditorRequest(req.id_request, {
      status: decision,
      review_notes: trimmedNotes || null,
    })
    delete notesByRequestId.value[req.id_request]
    const actionLabel = decision === RequestStatus.RequestApproved ? "approved" : "rejected"
    noticeMessage.value = `Editor request for @${req.user_name} ${actionLabel}.`
    await loadRequests()
  } catch (err) {
    resolveErrorById.value[req.id_request] =
      err instanceof Error && err.message
        ? err.message
        : "Unable to resolve this editor request."
  } finally {
    resolvingId.value = null
  }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <div
      v-if="noticeMessage"
      class="border border-light bg-white px-4 py-3 flex items-center justify-between gap-4 rounded-none"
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

    <fieldset
      class="border-t-0 border-l-0 border-r-0 border-b border-light p-0 m-0 flex flex-wrap gap-6"
      aria-label="Filter editor requests by status"
    >
      <button
        v-for="option in statusFilterOptions"
        :key="option.value || 'all'"
        type="button"
        class="bg-transparent rounded-none pb-2.5 -mb-px text-sm transition-colors"
        :class="
          statusFilter === option.value
            ? 'border-b-2 border-main font-bold text-main'
            : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
        "
        :aria-pressed="statusFilter === option.value"
        @click="statusFilter = option.value"
      >
        {{ option.label }}
      </button>
    </fieldset>

    <div v-if="isLoading" class="grid grid-cols-1 gap-4">
      <div v-for="n in 2" :key="n" class="h-48 bg-light border border-light rounded-none" />
    </div>

    <div
      v-else-if="errorMessage"
      role="alert"
      class="border border-main bg-white p-6 flex flex-col gap-3 rounded-none"
    >
      <p class="text-sm font-medium text-main">{{ errorMessage }}</p>
      <button type="button" class="button-side button--small w-fit" @click="loadRequests">
        Retry
      </button>
    </div>

    <div
      v-else-if="requests.length === 0"
      class="border border-light bg-white p-8 text-center flex flex-col items-center gap-2 rounded-none"
    >
      <p class="text-base font-bold text-main">No editor requests match this filter.</p>
      <p class="text-sm text-dull">
        Learner applications to become dictionary editors will appear here for review.
      </p>
    </div>

    <ul v-else class="flex flex-col gap-6">
      <li
        v-for="req in requests"
        :key="req.id_request"
        class="bg-white border border-light rounded-none p-6 sm:p-8 flex flex-col gap-6"
      >
        <!-- Sheet header -->
        <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4">
          <div class="flex flex-col gap-1.5 min-w-0">
            <p class="text-xs font-bold text-dull">Request / Editor promotion</p>
            <h2 class="text-2xl sm:text-3xl font-black tracking-tight text-main break-words">
              {{ req.user_full_name || req.user_name }}
            </h2>
            <p class="text-xs sm:text-sm text-side flex flex-wrap items-center gap-x-2 gap-y-1">
              <span class="font-bold text-main">@{{ req.user_name }}</span>
              <span v-if="req.institution_name" class="text-dull">·</span>
              <span v-if="req.institution_name">{{ req.institution_name }}</span>
              <span v-if="req.user_email" class="text-dull">·</span>
              <span v-if="req.user_email" class="text-dull">{{ req.user_email }}</span>
              <span v-if="formatDate(req.created_at)" class="text-dull">·</span>
              <span v-if="formatDate(req.created_at)" class="text-dull">
                {{ formatDate(req.created_at) }}
              </span>
            </p>
          </div>

          <span
            class="shrink-0 inline-flex items-center gap-1.5 h-7 px-3 border border-light bg-ground text-xs font-bold text-main rounded-none self-start"
          >
            <span aria-hidden="true" class="text-[10px] leading-none">▪</span>
            <span>{{ formatStatus(req.status) }}</span>
          </span>
        </div>

        <!-- Body: two-column desktop / stacked mobile -->
        <div class="border-t border-light pt-6 grid grid-cols-1 lg:grid-cols-[1fr_280px] gap-6 lg:gap-8">
          <div class="flex flex-col gap-3 min-w-0">
            <p class="text-xs font-bold text-dull">01 / Pedagogical justification</p>
            <p class="text-sm sm:text-base text-main leading-relaxed break-words whitespace-pre-line">
              {{ req.justification }}
            </p>
          </div>

          <div class="flex flex-col gap-3 lg:border-l lg:border-light lg:pl-8">
            <p class="text-xs font-bold text-dull">02 / Academic credential</p>

            <template v-if="isSafeUploadedMediaUrl(req.credentials_url)">
              <div class="border border-light bg-ground p-3">
                <img
                  :src="req.credentials_url!"
                  alt="Uploaded credentials document"
                  class="w-full max-h-40 object-cover border border-light bg-white"
                />
              </div>
              <div class="flex items-center justify-between gap-2 text-xs">
                <span class="inline-flex items-center gap-1.5 text-dull">
                  <FileText class="size-3.5" />
                  <span>Credential preview</span>
                </span>
                <a
                  :href="req.credentials_url!"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1 font-bold text-main underline"
                >
                  <span>View Credential</span>
                  <ExternalLink class="size-3.5" />
                </a>
              </div>
            </template>

            <template v-else-if="isSafeImageDataUrl(req.credentials_url)">
              <div class="border border-light bg-ground p-3">
                <img
                  :src="req.credentials_url!"
                  alt="Uploaded credentials document"
                  class="w-full max-h-40 object-cover border border-light bg-white"
                />
              </div>
              <span class="inline-flex items-center gap-1.5 text-xs text-dull">
                <FileText class="size-3.5" />
                <span>Credential preview</span>
              </span>
            </template>

            <p v-else class="text-xs text-dull">No credential document attached.</p>
          </div>
        </div>

        <!-- Pending review notes & decision footer -->
        <template v-if="req.status === RequestStatus.RequestPending">
          <div class="border-t border-light pt-6 flex flex-col gap-2">
            <div class="flex items-center justify-between gap-2">
              <label
                :for="`editor-review-notes-${req.id_request}`"
                class="text-xs font-bold text-dull"
              >
                03 / Review
              </label>
              <span class="text-xs text-dull">Optional</span>
            </div>
            <p class="text-sm font-bold text-main">Review notes</p>
            <textarea
              :id="`editor-review-notes-${req.id_request}`"
              v-model="notesByRequestId[req.id_request]"
              :disabled="resolvingId === req.id_request"
              class="field !h-auto min-h-20 py-3 w-full bg-ground"
              style="field-sizing: content"
              placeholder="Add a note about this request..."
            />
          </div>

          <div
            v-if="resolveErrorById[req.id_request]"
            role="alert"
            class="border border-main bg-ground p-3 text-sm font-medium text-main rounded-none"
          >
            {{ resolveErrorById[req.id_request] }}
          </div>

          <div
            class="border-t border-light pt-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
          >
            <p class="text-xs font-bold text-dull">Decision / Editor access</p>
            <div class="flex flex-col-reverse sm:flex-row items-stretch sm:items-center gap-3">
              <button
                type="button"
                class="button-side button--small bg-white"
                :disabled="resolvingId === req.id_request"
                @click="resolveRequest(req, RequestStatus.RequestRejected)"
              >
                Reject Request
              </button>
              <button
                type="button"
                class="button-main button--small gap-1.5"
                :disabled="resolvingId === req.id_request"
                @click="resolveRequest(req, RequestStatus.RequestApproved)"
              >
                <Check class="size-3.5" />
                <span>{{ resolvingId === req.id_request ? "Saving..." : "Approve Editor" }}</span>
              </button>
            </div>
          </div>
        </template>

        <!-- Resolved review notes -->
        <div
          v-else-if="req.review_notes"
          class="border-t border-light pt-5 flex flex-col gap-1.5"
        >
          <p class="text-xs font-bold text-dull">03 / Review</p>
          <p class="text-sm text-side border-l-2 border-light pl-3">{{ req.review_notes }}</p>
        </div>
      </li>
    </ul>
  </div>
</template>
