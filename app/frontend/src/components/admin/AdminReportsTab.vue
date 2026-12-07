<script setup lang="ts">
import { ref, watch } from "vue"
import { api } from "@/api"
import AppDialog from "@/components/ui/AppDialog.vue"
import type { ContentReport } from "@bindings/palabrario/pkg/models/index.js"

type ReportStatusFilter = "PENDING" | "RESOLVED_HIDDEN" | "RESOLVED_AMENDED" | "DISMISSED" | ""
type ReportResolutionStatus = "RESOLVED_HIDDEN" | "RESOLVED_AMENDED" | "DISMISSED"

const statusFilter = ref<ReportStatusFilter>("PENDING")
const reports = ref<ContentReport[]>([])
const isLoading = ref(true)
const errorMessage = ref<string | null>(null)
const noticeMessage = ref<string | null>(null)

const isResolveOpen = ref(false)
const activeReport = ref<ContentReport | null>(null)
const resolutionStatus = ref<ReportResolutionStatus>("RESOLVED_HIDDEN")
const resolutionNotes = ref("")
const isSubmitting = ref(false)
const resolveError = ref<string | null>(null)

let requestId = 0

const statusFilterOptions: Array<{ value: ReportStatusFilter; label: string }> = [
  { value: "PENDING", label: "Pending" },
  { value: "RESOLVED_HIDDEN", label: "Hidden" },
  { value: "RESOLVED_AMENDED", label: "Amended" },
  { value: "DISMISSED", label: "Dismissed" },
  { value: "", label: "All" },
]

const resolutionOptions: Array<{ value: ReportResolutionStatus; label: string }> = [
  { value: "RESOLVED_HIDDEN", label: "Hide content" },
  { value: "RESOLVED_AMENDED", label: "Mark amended" },
  { value: "DISMISSED", label: "Dismiss report" },
]

function formatTargetType(targetType: string): string {
  switch (targetType) {
    case "WORD":
      return "Word"
    case "SENSE":
      return "Sense"
    case "EXAMPLE":
      return "Example"
    default:
      return targetType
  }
}

function formatReason(reason: string): string {
  switch (reason) {
    case "INACCURATE":
    case "INACCURATE_DEFINITION":
      return "Inaccurate"
    case "OFFENSIVE_UNMARKED":
      return "Unmarked offensive content"
    case "SPAM_OR_VANDALISM":
      return "Spam or vandalism"
    case "DUPLICATE":
      return "Duplicate"
    case "OTHER":
      return "Other"
    default:
      return reason
  }
}

function formatStatus(status: string): string {
  switch (status) {
    case "PENDING":
      return "Pending"
    case "RESOLVED_HIDDEN":
      return "Hidden"
    case "RESOLVED_AMENDED":
      return "Amended"
    case "DISMISSED":
      return "Dismissed"
    default:
      return status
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

async function loadReports() {
  const currentId = ++requestId
  isLoading.value = true
  errorMessage.value = null
  try {
    const items = await api.curation.listReports(statusFilter.value || undefined)
    if (currentId !== requestId) return
    reports.value = items ?? []
  } catch (err) {
    if (currentId !== requestId) return
    errorMessage.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to load content reports."
  } finally {
    if (currentId === requestId) {
      isLoading.value = false
    }
  }
}

watch(
  statusFilter,
  () => {
    void loadReports()
  },
  { immediate: true },
)

function openResolveDialog(report: ContentReport) {
  activeReport.value = report
  resolutionStatus.value = "RESOLVED_HIDDEN"
  resolutionNotes.value = ""
  resolveError.value = null
  isResolveOpen.value = true
}

async function submitResolution() {
  if (!activeReport.value || isSubmitting.value) return
  isSubmitting.value = true
  resolveError.value = null
  try {
    const trimmedNotes = resolutionNotes.value.trim()
    await api.curation.resolveReport(activeReport.value.id_report, {
      status: resolutionStatus.value,
      resolution_notes: trimmedNotes || null,
    })
    isResolveOpen.value = false
    noticeMessage.value = `Report resolved as ${formatStatus(resolutionStatus.value).toLowerCase()}.`
    await loadReports()
  } catch (err) {
    resolveError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to resolve this content report."
  } finally {
    isSubmitting.value = false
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
      aria-label="Filter content reports by status"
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
      <div v-for="n in 3" :key="n" class="h-36 bg-light border border-light rounded-none" />
    </div>

    <div
      v-else-if="errorMessage"
      role="alert"
      class="border border-main bg-white p-6 flex flex-col gap-3 rounded-none"
    >
      <p class="text-sm font-medium text-main">{{ errorMessage }}</p>
      <button type="button" class="button-side button--small w-fit" @click="loadReports">
        Retry
      </button>
    </div>

    <div
      v-else-if="reports.length === 0"
      class="border border-light bg-white p-8 text-center flex flex-col items-center gap-2 rounded-none"
    >
      <p class="text-base font-bold text-main">No content reports match this filter.</p>
      <p class="text-sm text-dull">
        Community reports on lemmas, senses, and examples will appear here for moderation.
      </p>
    </div>

    <ul v-else class="flex flex-col gap-6">
      <li
        v-for="report in reports"
        :key="report.id_report"
        class="bg-white border border-light rounded-none p-6 sm:p-8 flex flex-col gap-5"
      >
        <!-- Header -->
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="badge-main">{{ formatTargetType(report.target_type) }}</span>
            <span class="badge-side">{{ formatReason(report.reason) }}</span>
          </div>

          <span
            class="inline-flex items-center gap-1.5 h-7 px-3 border border-light bg-ground text-xs font-bold text-main rounded-none"
          >
            <span aria-hidden="true" class="text-[10px] leading-none">▪</span>
            <span>{{ formatStatus(report.status) }}</span>
          </span>
        </div>

        <!-- Body -->
        <div class="border-t border-light pt-5 flex flex-col gap-2 min-w-0">
          <p class="text-xs font-bold text-dull">01 / Report details</p>
          <p class="text-lg font-black text-main break-words">
            {{ report.target_preview }}
          </p>
          <p class="text-sm text-side leading-relaxed break-words">
            {{ report.details }}
          </p>
          <p
            v-if="report.resolution_notes"
            class="text-xs text-side border-l-2 border-light pl-3 mt-2"
          >
            Resolution note: {{ report.resolution_notes }}
          </p>
        </div>

        <!-- Metadata footer -->
        <div
          class="border-t border-light pt-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <p class="text-xs text-dull">
            Reported by <span class="font-bold text-side">@{{ report.reporter_user_name }}</span>
            <span v-if="formatDate(report.created_at)"> · {{ formatDate(report.created_at) }}</span>
          </p>

          <button
            v-if="report.status === 'PENDING'"
            type="button"
            class="button-side button--small bg-white w-fit"
            @click="openResolveDialog(report)"
          >
            Resolve Report
          </button>
        </div>
      </li>
    </ul>

    <AppDialog
      v-model:open="isResolveOpen"
      title="Resolve Content Report"
      description="Choose a moderation outcome and optional notes for this report."
      size="md"
    >
      <form v-if="activeReport" class="flex flex-col gap-4" @submit.prevent="submitResolution">
        <div class="border border-light bg-ground p-3 flex flex-col gap-1 rounded-none">
          <p class="text-xs font-bold text-dull">
            {{ formatTargetType(activeReport.target_type) }} · {{ formatReason(activeReport.reason) }}
          </p>
          <p class="text-sm font-bold text-main">{{ activeReport.target_preview }}</p>
          <p class="text-xs text-side">{{ activeReport.details }}</p>
        </div>

        <div class="flex flex-col gap-2">
          <span class="section-label !mb-0">Moderation outcome</span>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="option in resolutionOptions"
              :key="option.value"
              type="button"
              class="button--small"
              :class="resolutionStatus === option.value ? 'button-main' : 'button-side'"
              :aria-pressed="resolutionStatus === option.value"
              @click="resolutionStatus = option.value"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="flex flex-col gap-2">
          <label for="report-resolution-notes" class="section-label !mb-0">
            Resolution notes (optional)
          </label>
          <textarea
            id="report-resolution-notes"
            v-model="resolutionNotes"
            class="field !h-auto min-h-20 py-3 w-full"
            style="field-sizing: content"
            placeholder="Document why this report was hidden, amended, or dismissed..."
          />
        </div>

        <div
          v-if="resolveError"
          role="alert"
          class="border border-main bg-ground p-3 text-sm font-medium text-main rounded-none"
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
            {{ isSubmitting ? "Saving..." : "Confirm Resolution" }}
          </button>
        </div>
      </form>
    </AppDialog>
  </div>
</template>
