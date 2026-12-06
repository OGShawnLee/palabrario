<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from "vue"
import { Check, Copy } from "lucide-vue-next"
import { api } from "@/api"
import AppDialog from "@/components/ui/AppDialog.vue"
import { AccountRole, type InvitationTicket } from "@bindings/palabrario/pkg/models/index.js"

const activeOnly = ref(true)
const tickets = ref<InvitationTicket[]>([])
const isLoading = ref(true)
const errorMessage = ref<string | null>(null)
const noticeMessage = ref<string | null>(null)

const copiedTicketId = ref<string | null>(null)
let copyTimeout: ReturnType<typeof setTimeout> | null = null

const isIssueOpen = ref(false)
const ticketCode = ref("")
const grantedRole = ref<AccountRole.RoleLearner | AccountRole.RoleEditor>(AccountRole.RoleLearner)
const institutionName = ref("")
const maxUses = ref(1)
const expiresAt = ref("")
const isIssuing = ref(false)
const issueError = ref<string | null>(null)

const isRevokeOpen = ref(false)
const ticketToRevoke = ref<InvitationTicket | null>(null)
const isRevoking = ref(false)
const revokeError = ref<string | null>(null)

let requestSeq = 0

function formatRoleLabel(role: AccountRole): string {
  switch (role) {
    case AccountRole.RoleEditor:
      return "Editor"
    case AccountRole.RoleAdmin:
      return "Admin"
    case AccountRole.RoleLearner:
    default:
      return "Learner"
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

async function loadTickets() {
  const currentSeq = ++requestSeq
  isLoading.value = true
  errorMessage.value = null
  try {
    const items = await api.governance.listInvitationTickets(activeOnly.value)
    if (currentSeq !== requestSeq) return
    tickets.value = items ?? []
  } catch (err) {
    if (currentSeq !== requestSeq) return
    errorMessage.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to load invitation tickets."
  } finally {
    if (currentSeq === requestSeq) {
      isLoading.value = false
    }
  }
}

watch(
  activeOnly,
  () => {
    void loadTickets()
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (copyTimeout) clearTimeout(copyTimeout)
})

async function copyCode(ticket: InvitationTicket) {
  try {
    await navigator.clipboard.writeText(ticket.code)
    copiedTicketId.value = ticket.id_ticket
    if (copyTimeout) clearTimeout(copyTimeout)
    copyTimeout = setTimeout(() => {
      copiedTicketId.value = null
    }, 2000)
  } catch {
    noticeMessage.value = `Ticket code: ${ticket.code}`
  }
}

function openIssueDialog() {
  ticketCode.value = ""
  grantedRole.value = AccountRole.RoleLearner
  institutionName.value = ""
  maxUses.value = 1
  expiresAt.value = ""
  issueError.value = null
  isIssueOpen.value = true
}

async function submitIssueTicket() {
  if (isIssuing.value) return
  if (!Number.isFinite(maxUses.value) || maxUses.value < 1) {
    issueError.value = "Max uses must be at least 1."
    return
  }

  let parsedExpiresAt: string | null = null
  if (expiresAt.value.trim()) {
    const parsed = new Date(expiresAt.value)
    if (Number.isNaN(parsed.getTime())) {
      issueError.value = "Please enter a valid expiration date."
      return
    }
    parsedExpiresAt = parsed.toISOString()
  }

  isIssuing.value = true
  issueError.value = null
  try {
    const trimmedCode = ticketCode.value.trim()
    const trimmedInstitution = institutionName.value.trim()
    const created = await api.governance.createInvitationTicket({
      code: trimmedCode ? trimmedCode : null,
      granted_role: grantedRole.value,
      institution_name: trimmedInstitution ? trimmedInstitution : null,
      max_uses: Math.floor(maxUses.value),
      expires_at: parsedExpiresAt,
    })
    isIssueOpen.value = false
    noticeMessage.value = `Issued invitation ticket ${created.code}.`
    await loadTickets()
  } catch (err) {
    issueError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to issue invitation ticket."
  } finally {
    isIssuing.value = false
  }
}

function openRevokeDialog(ticket: InvitationTicket) {
  ticketToRevoke.value = ticket
  revokeError.value = null
  isRevokeOpen.value = true
}

async function confirmRevoke() {
  if (!ticketToRevoke.value || isRevoking.value) return
  isRevoking.value = true
  revokeError.value = null
  try {
    await api.governance.revokeInvitationTicket(ticketToRevoke.value.id_ticket)
    const code = ticketToRevoke.value.code
    isRevokeOpen.value = false
    ticketToRevoke.value = null
    noticeMessage.value = `Revoked invitation ticket ${code}.`
    await loadTickets()
  } catch (err) {
    revokeError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to revoke invitation ticket."
  } finally {
    isRevoking.value = false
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

    <div class="border-b border-light flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap gap-6" role="group" aria-label="Filter invitation tickets">
        <button
          type="button"
          class="bg-transparent rounded-none pb-2.5 -mb-px text-sm transition-colors"
          :class="
            activeOnly
              ? 'border-b-2 border-main font-bold text-main'
              : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
          "
          :aria-pressed="activeOnly"
          @click="activeOnly = true"
        >
          Active
        </button>
        <button
          type="button"
          class="bg-transparent rounded-none pb-2.5 -mb-px text-sm transition-colors"
          :class="
            !activeOnly
              ? 'border-b-2 border-main font-bold text-main'
              : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
          "
          :aria-pressed="!activeOnly"
          @click="activeOnly = false"
        >
          All
        </button>
      </div>

      <button
        type="button"
        class="button-main button--small mb-2"
        @click="openIssueDialog"
      >
        Issue Ticket
      </button>
    </div>

    <div v-if="isLoading" class="grid grid-cols-1 gap-3">
      <div v-for="n in 3" :key="n" class="h-24 bg-light border border-light rounded-none" />
    </div>

    <div
      v-else-if="errorMessage"
      role="alert"
      class="border border-main bg-white p-6 flex flex-col gap-3 rounded-none"
    >
      <p class="text-sm font-medium text-main">{{ errorMessage }}</p>
      <button type="button" class="button-side button--small w-fit" @click="loadTickets">
        Retry
      </button>
    </div>

    <div
      v-else-if="tickets.length === 0"
      class="border border-light bg-white p-8 text-center flex flex-col items-center gap-3 rounded-none"
    >
      <p class="text-base font-bold text-main">No invitation tickets found.</p>
      <p class="text-sm text-dull">
        Issue single-use or cohort invitation tickets to onboard learners and institutional editors.
      </p>
      <button type="button" class="button-main button--small" @click="openIssueDialog">
        Issue Ticket
      </button>
    </div>

    <ul v-else class="bg-white border border-light rounded-none divide-y divide-light">
      <li
        v-for="ticket in tickets"
        :key="ticket.id_ticket"
        class="p-6 sm:p-8 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
      >
        <div class="flex flex-col gap-2 min-w-0">
          <div class="flex flex-wrap items-center gap-3">
            <span class="font-sans text-base font-bold text-main">{{ ticket.code }}</span>
            <span class="badge-main">{{ formatRoleLabel(ticket.granted_role) }}</span>
            <span class="badge-side">{{ ticket.is_active ? "Active" : "Revoked" }}</span>
          </div>

          <p class="text-xs text-dull">
            <span v-if="ticket.institution_name">{{ ticket.institution_name }} · </span>
            <span class="tabular-nums">{{ ticket.current_uses }} / {{ ticket.max_uses }} uses</span>
            <span v-if="formatDate(ticket.expires_at)">
              · Expires {{ formatDate(ticket.expires_at) }}
            </span>
            <span v-else> · No expiration</span>
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <button
            type="button"
            class="button-side button--small bg-white gap-1.5"
            @click="copyCode(ticket)"
          >
            <Check v-if="copiedTicketId === ticket.id_ticket" class="size-3.5" />
            <Copy v-else class="size-3.5" />
            <span>{{ copiedTicketId === ticket.id_ticket ? "Copied" : "Copy code" }}</span>
          </button>

          <button
            v-if="ticket.is_active"
            type="button"
            class="button-side button--small bg-white"
            @click="openRevokeDialog(ticket)"
          >
            Revoke
          </button>
        </div>
      </li>
    </ul>

    <AppDialog
      v-model:open="isIssueOpen"
      title="Issue Invitation Ticket"
      description="Create a single-use or multi-use institutional invitation ticket."
      size="md"
    >
      <form class="flex flex-col gap-4" @submit.prevent="submitIssueTicket">
        <div class="flex flex-col gap-2">
          <label for="ticket-code-input" class="section-label !mb-0">
            Custom code (optional)
          </label>
          <input
            id="ticket-code-input"
            v-model="ticketCode"
            type="text"
            class="field w-full bg-white"
            placeholder="Leave blank to auto-generate"
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="flex flex-col gap-2">
            <label for="ticket-role-select" class="section-label !mb-0">
              Granted role
            </label>
            <select
              id="ticket-role-select"
              v-model="grantedRole"
              class="field w-full bg-white"
            >
              <option :value="AccountRole.RoleLearner">Learner</option>
              <option :value="AccountRole.RoleEditor">Editor</option>
            </select>
          </div>

          <div class="flex flex-col gap-2">
            <label for="ticket-max-uses" class="section-label !mb-0">
              Max uses
            </label>
            <input
              id="ticket-max-uses"
              v-model.number="maxUses"
              type="number"
              min="1"
              required
              class="field w-full bg-white"
            />
          </div>
        </div>

        <div class="flex flex-col gap-2">
          <label for="ticket-institution" class="section-label !mb-0">
            Institution name (optional)
          </label>
          <input
            id="ticket-institution"
            v-model="institutionName"
            type="text"
            class="field w-full bg-white"
            placeholder="e.g. Facultad de Filosofía y Letras UNAM"
          />
        </div>

        <div class="flex flex-col gap-2">
          <label for="ticket-expires-at" class="section-label !mb-0">
            Expiration date (optional)
          </label>
          <input
            id="ticket-expires-at"
            v-model="expiresAt"
            type="datetime-local"
            class="field w-full bg-white"
          />
        </div>

        <div
          v-if="issueError"
          role="alert"
          class="border border-main bg-ground p-3 text-sm font-medium text-main rounded-none"
        >
          {{ issueError }}
        </div>

        <div class="flex items-center justify-end gap-2 pt-2 border-t border-light">
          <button
            type="button"
            class="button-side button--small"
            :disabled="isIssuing"
            @click="isIssueOpen = false"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="button-main button--small"
            :disabled="isIssuing"
          >
            {{ isIssuing ? "Issuing..." : "Issue Ticket" }}
          </button>
        </div>
      </form>
    </AppDialog>

    <AppDialog
      v-model:open="isRevokeOpen"
      title="Revoke Invitation Ticket"
      description="Confirm revocation of this active invitation ticket."
      size="sm"
    >
      <div v-if="ticketToRevoke" class="flex flex-col gap-6">
        <p class="text-sm text-side">
          Revoking <span class="font-sans font-bold text-main">{{ ticketToRevoke.code }}</span> will immediately prevent any further redemptions.
        </p>

        <div
          v-if="revokeError"
          role="alert"
          class="border border-main bg-ground p-3 text-sm font-medium text-main rounded-none"
        >
          {{ revokeError }}
        </div>

        <div class="flex items-center justify-end gap-2 pt-2 border-t border-light">
          <button
            type="button"
            class="button-side button--small"
            :disabled="isRevoking"
            @click="isRevokeOpen = false"
          >
            Cancel
          </button>
          <button
            type="button"
            class="button-main button--small"
            :disabled="isRevoking"
            @click="confirmRevoke"
          >
            {{ isRevoking ? "Revoking..." : "Confirm Revoke" }}
          </button>
        </div>
      </div>
    </AppDialog>
  </div>
</template>
