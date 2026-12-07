<script setup lang="ts">
import { computed, reactive, ref } from "vue"
import { Check } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"

const utf8Encoder = new TextEncoder()

const passwordForm = reactive({
  current_password: "",
  new_password: "",
  confirm_password: "",
})
const isChangingPassword = ref(false)
const passwordError = ref<string | null>(null)
const passwordSuccess = ref<string | null>(null)

const newPasswordBytes = computed(() => utf8Encoder.encode(passwordForm.new_password).length)
const isPasswordFormValid = computed(
  () =>
    passwordForm.current_password.length > 0 &&
    newPasswordBytes.value >= 8 &&
    newPasswordBytes.value <= 72 &&
    passwordForm.new_password === passwordForm.confirm_password,
)

async function submitPasswordChange() {
  if (isChangingPassword.value) return
  passwordError.value = null
  passwordSuccess.value = null

  if (!passwordForm.current_password) {
    passwordError.value = "Current password is required."
    return
  }
  if (newPasswordBytes.value < 8 || newPasswordBytes.value > 72) {
    passwordError.value = "New password must be between 8 and 72 bytes."
    return
  }
  if (passwordForm.new_password !== passwordForm.confirm_password) {
    passwordError.value = "New password and confirmation do not match."
    return
  }

  isChangingPassword.value = true
  try {
    await api.auth.changePassword({
      current_password: passwordForm.current_password,
      new_password: passwordForm.new_password,
    })
    passwordForm.current_password = ""
    passwordForm.new_password = ""
    passwordForm.confirm_password = ""
    passwordSuccess.value = "Password updated successfully."
  } catch (err) {
    passwordError.value =
      err instanceof Error && err.message ? err.message : "Unable to change password."
  } finally {
    isChangingPassword.value = false
  }
}
</script>

<template>
  <section class="border border-light bg-white p-6 flex flex-col gap-6">
    <div class="border-b border-light pb-4 flex flex-col gap-1">
      <h2 class="text-xl font-black text-main">Password</h2>
      <p class="text-sm text-side">
        Rotate your account password. Active sessions remain protected against token reuse.
      </p>
    </div>

    <form class="flex flex-col gap-4" novalidate @submit.prevent="submitPasswordChange">
      <FormField field-id="settings-current-password" label="Current password">
        <input
          id="settings-current-password"
          v-model="passwordForm.current_password"
          type="password"
          required
          autocomplete="current-password"
          aria-label="Current password"
          class="field w-full bg-white text-main"
          :disabled="isChangingPassword"
        />
      </FormField>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <FormField
          field-id="settings-new-password"
          label="New password"
          hint="8 to 72 characters."
        >
          <input
            id="settings-new-password"
            v-model="passwordForm.new_password"
            type="password"
            required
            minlength="8"
            autocomplete="new-password"
            aria-label="New password"
            class="field w-full bg-white text-main"
            :disabled="isChangingPassword"
          />
        </FormField>

        <FormField field-id="settings-confirm-password" label="Confirm new password">
          <input
            id="settings-confirm-password"
            v-model="passwordForm.confirm_password"
            type="password"
            required
            minlength="8"
            autocomplete="new-password"
            aria-label="Confirm new password"
            class="field w-full bg-white text-main"
            :disabled="isChangingPassword"
          />
        </FormField>
      </div>

      <p
        v-if="
          passwordForm.confirm_password.length > 0 &&
          passwordForm.new_password !== passwordForm.confirm_password
        "
        class="text-xs font-medium text-main"
      >
        Passwords do not match.
      </p>

      <div
        v-if="passwordError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main"
      >
        {{ passwordError }}
      </div>

      <div
        v-if="passwordSuccess"
        class="border border-light bg-ground px-4 py-3 flex items-center gap-2 text-sm font-medium text-main"
      >
        <Check class="size-4 shrink-0" />
        <span>{{ passwordSuccess }}</span>
      </div>

      <div class="flex justify-end pt-2 border-t border-light">
        <button
          type="submit"
          class="button-main cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="!isPasswordFormValid || isChangingPassword"
        >
          {{ isChangingPassword ? "Updating..." : "Update Password" }}
        </button>
      </div>
    </form>
  </section>
</template>
