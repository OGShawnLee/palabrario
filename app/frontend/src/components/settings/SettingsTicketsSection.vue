<script setup lang="ts">
import { ref } from "vue"
import { Check, Ticket } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import { useAuth } from "@/composables/useAuth"
import { AccountRole } from "@bindings/palabrario/pkg/models/index.js"

const { currentUser, setUser } = useAuth()

const ticketCode = ref("")
const isRedeemingTicket = ref(false)
const ticketError = ref<string | null>(null)
const ticketSuccess = ref<string | null>(null)

async function redeemTicket() {
  if (isRedeemingTicket.value) return
  ticketError.value = null
  ticketSuccess.value = null

  const code = ticketCode.value.trim()
  if (!code) {
    ticketError.value = "Please enter an invitation ticket code."
    return
  }

  const previousRole = currentUser.value?.role
  isRedeemingTicket.value = true
  try {
    const updatedUser = await api.governance.redeemInvitationTicket({ code })
    setUser(updatedUser)
    ticketCode.value = ""
    if (previousRole !== updatedUser.role && updatedUser.role === AccountRole.RoleEditor) {
      ticketSuccess.value = "Invitation ticket redeemed. Your account now has Editor privileges."
    } else {
      ticketSuccess.value = "Invitation ticket redeemed successfully."
    }
  } catch (err) {
    ticketError.value =
      err instanceof Error && err.message ? err.message : "Unable to redeem invitation ticket."
  } finally {
    isRedeemingTicket.value = false
  }
}
</script>

<template>
  <section class="border border-light bg-white p-6 flex flex-col gap-6">
    <div class="border-b border-light pb-4 flex flex-col gap-1">
      <div class="flex items-center gap-2">
        <Ticket class="size-5 text-main" />
        <h2 class="text-xl font-black text-main">Invitation Ticket</h2>
      </div>
      <p class="text-sm text-side">
        Redeem an institutional invitation code to claim cohort membership or an instant role upgrade.
      </p>
    </div>

    <form class="flex flex-col gap-4" novalidate @submit.prevent="redeemTicket">
      <FormField
        field-id="settings-ticket-code"
        label="Ticket code"
        hint="Enter the alphanumeric code issued by an administrator or partner institution."
      >
        <div class="flex flex-col sm:flex-row gap-3">
          <input
            id="settings-ticket-code"
            v-model="ticketCode"
            type="text"
            aria-label="Ticket code"
            placeholder="e.g. PAL-UNAM-2026"
            class="field flex-1 bg-white text-main"
            :disabled="isRedeemingTicket"
          />
          <button
            type="submit"
            class="button-main shrink-0 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            :disabled="!ticketCode.trim() || isRedeemingTicket"
          >
            {{ isRedeemingTicket ? "Redeeming..." : "Redeem Ticket" }}
          </button>
        </div>
      </FormField>

      <div
        v-if="ticketError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main"
      >
        {{ ticketError }}
      </div>

      <div
        v-if="ticketSuccess"
        class="border border-light bg-ground px-4 py-3 flex items-center gap-2 text-sm font-medium text-main"
      >
        <Check class="size-4 shrink-0" />
        <span>{{ ticketSuccess }}</span>
      </div>
    </form>
  </section>
</template>
