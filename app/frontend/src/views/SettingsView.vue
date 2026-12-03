<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue"
import { RouterLink } from "vue-router"
import { Check, ExternalLink, Ticket, Upload } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import { useAuth } from "@/composables/useAuth"
import { REGIONS } from "@/data/regions"
import {
  AccountRole,
  RequestStatus,
  type EditorRequest,
} from "@bindings/palabrario/pkg/models/index.js"

const MAX_IMAGE_BYTES = 5 * 1024 * 1024
const utf8Encoder = new TextEncoder()

const { currentUser, setUser } = useAuth()

// --- Profile & Anchor Dialect ---
const profileForm = reactive({
  name: "",
  anchor_dialect: "MX",
  avatar_url: "",
})
const isUploadingAvatar = ref(false)
const avatarError = ref<string | null>(null)
const isSavingProfile = ref(false)
const profileError = ref<string | null>(null)
const profileSuccess = ref<string | null>(null)

watch(
  currentUser,
  (user) => {
    if (!user) return
    profileForm.name = user.name
    profileForm.anchor_dialect = user.anchor_dialect || "MX"
    profileForm.avatar_url = user.avatar_url ?? ""
  },
  { immediate: true },
)

const trimmedProfileNameLen = computed(() => Array.from(profileForm.name.trim()).length)
const isProfileValid = computed(
  () =>
    trimmedProfileNameLen.value >= 2 &&
    trimmedProfileNameLen.value <= 100 &&
    Boolean(profileForm.anchor_dialect),
)
const hasPendingAvatarChange = computed(
  () => profileForm.avatar_url !== (currentUser.value?.avatar_url ?? ""),
)

const roleLabel = computed(() => {
  switch (currentUser.value?.role) {
    case AccountRole.RoleAdmin:
      return "Admin"
    case AccountRole.RoleEditor:
      return "Editor"
    default:
      return "Learner"
  }
})

const isEditorialRole = computed(
  () =>
    currentUser.value?.role === AccountRole.RoleEditor ||
    currentUser.value?.role === AccountRole.RoleAdmin,
)

async function handleAvatarUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  avatarError.value = null
  profileError.value = null
  profileSuccess.value = null

  if (file.size === 0) {
    avatarError.value = "Selected image file is empty."
    input.value = ""
    return
  }
  if (file.size > MAX_IMAGE_BYTES) {
    avatarError.value = "Avatar image must be 5 MB or smaller."
    input.value = ""
    return
  }

  isUploadingAvatar.value = true
  try {
    const buffer = await file.arrayBuffer()
    const bytes = Array.from(new Uint8Array(buffer))
    const uploaded = await api.media.uploadImage("avatar", file.name, bytes)
    profileForm.avatar_url = uploaded.url
  } catch (err) {
    avatarError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload avatar image."
  } finally {
    input.value = ""
    isUploadingAvatar.value = false
  }
}

function removeAvatar() {
  profileForm.avatar_url = ""
  avatarError.value = null
  profileSuccess.value = null
}

async function saveProfile() {
  if (isSavingProfile.value || isUploadingAvatar.value) return
  profileError.value = null
  profileSuccess.value = null

  const trimmedName = profileForm.name.trim()
  const nameLen = Array.from(trimmedName).length
  if (nameLen < 2 || nameLen > 100) {
    profileError.value = "Display name must be between 2 and 100 characters."
    return
  }

  isSavingProfile.value = true
  try {
    const updatedUser = await api.auth.updateProfile({
      name: trimmedName,
      anchor_dialect: profileForm.anchor_dialect,
      avatar_url: profileForm.avatar_url.trim() || null,
    })
    setUser(updatedUser)
    profileSuccess.value = "Profile and anchor dialect updated."
  } catch (err) {
    profileError.value =
      err instanceof Error && err.message ? err.message : "Unable to update profile."
  } finally {
    isSavingProfile.value = false
  }
}

// --- Password Change ---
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

// --- Invitation Ticket Redemption (CU04) ---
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

// --- Editor Application (CU02, RN02) ---
const myRequests = ref<EditorRequest[]>([])
const isLoadingRequests = ref(false)
const requestsError = ref<string | null>(null)

const applicationForm = reactive({
  institution_name: "",
  justification: "",
  credentials_url: "",
})
const isUploadingCredentials = ref(false)
const credentialsError = ref<string | null>(null)
const isSubmittingApplication = ref(false)
const applicationError = ref<string | null>(null)
const applicationSuccess = ref<string | null>(null)

let requestsSeq = 0

const hasPendingRequest = computed(() =>
  myRequests.value.some((req) => req.status === RequestStatus.RequestPending),
)

const trimmedInstitutionLength = computed(() => applicationForm.institution_name.trim().length)
const trimmedJustificationLength = computed(() => applicationForm.justification.trim().length)
const isApplicationValid = computed(
  () =>
    trimmedInstitutionLength.value >= 3 &&
    trimmedInstitutionLength.value <= 150 &&
    trimmedJustificationLength.value >= 20 &&
    !isSubmittingApplication.value &&
    !isUploadingCredentials.value,
)

function formatRequestStatus(status: RequestStatus | string): string {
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

function isImageDataUrl(url?: string | null): boolean {
  if (!url) return false
  return /^data:image\/(png|jpeg|webp);base64,[a-z0-9+/=]+$/i.test(url.trim())
}

async function loadMyEditorRequests() {
  if (!currentUser.value || isEditorialRole.value) {
    myRequests.value = []
    requestsError.value = null
    isLoadingRequests.value = false
    return
  }

  const seq = ++requestsSeq
  isLoadingRequests.value = true
  requestsError.value = null
  try {
    const items = await api.governance.listMyEditorRequests()
    if (seq !== requestsSeq) return
    myRequests.value = items ?? []
  } catch (err) {
    if (seq !== requestsSeq) return
    requestsError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to load your editor applications."
  } finally {
    if (seq === requestsSeq) {
      isLoadingRequests.value = false
    }
  }
}

watch(
  () => [currentUser.value?.id_user, currentUser.value?.role] as const,
  () => {
    void loadMyEditorRequests()
  },
  { immediate: true },
)

async function handleCredentialsUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  credentialsError.value = null
  if (file.size === 0) {
    credentialsError.value = "Selected credentials image is empty."
    input.value = ""
    return
  }
  if (file.size > MAX_IMAGE_BYTES) {
    credentialsError.value = "Credentials image must be 5 MB or smaller."
    input.value = ""
    return
  }

  isUploadingCredentials.value = true
  try {
    const buffer = await file.arrayBuffer()
    const bytes = Array.from(new Uint8Array(buffer))
    const uploaded = await api.media.uploadImage("credentials", file.name, bytes)
    applicationForm.credentials_url = uploaded.url
  } catch (err) {
    credentialsError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload credentials image."
  } finally {
    input.value = ""
    isUploadingCredentials.value = false
  }
}

async function submitEditorApplication() {
  if (isSubmittingApplication.value || isUploadingCredentials.value) return
  applicationError.value = null
  applicationSuccess.value = null

  const institution = applicationForm.institution_name.trim()
  const justification = applicationForm.justification.trim()
  const credentialsUrl = applicationForm.credentials_url.trim()

  if (institution.length < 3 || institution.length > 150) {
    applicationError.value = "Institution name must be between 3 and 150 characters."
    return
  }
  if (justification.length < 20) {
    applicationError.value = "Justification must be at least 20 characters."
    return
  }

  isSubmittingApplication.value = true
  try {
    const created = await api.governance.createEditorRequest({
      institution_name: institution,
      justification,
      credentials_url: credentialsUrl || null,
    })
    myRequests.value = [created, ...myRequests.value]
    applicationForm.institution_name = ""
    applicationForm.justification = ""
    applicationForm.credentials_url = ""
    applicationSuccess.value = "Editor application submitted for administrator review."
  } catch (err) {
    applicationError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to submit editor application."
  } finally {
    isSubmittingApplication.value = false
  }
}
</script>

<template>
  <main class="max-w-4xl w-full mx-auto px-4 pt-4 pb-20 flex flex-col gap-10">
    <header class="pb-6 border-b border-light flex flex-col sm:flex-row sm:items-end justify-between gap-4">
      <div class="flex flex-col gap-2">
        <p class="section-label !mb-0">Account &amp; governance</p>
        <h1 class="text-3xl sm:text-4xl font-black tracking-tight text-main">
          Settings
        </h1>
        <p class="text-sm text-side">
          Manage your profile, anchor dialect, security credentials, invitation tickets, and editorial access.
        </p>
      </div>
      <div v-if="currentUser" class="flex items-center gap-2 shrink-0">
        <span class="badge-side">@{{ currentUser.user_name }}</span>
        <span :class="isEditorialRole ? 'badge-main' : 'badge-side'">{{ roleLabel }}</span>
      </div>
    </header>

    <!-- Section 1: Profile & Anchor Dialect -->
    <section class="border border-light bg-white p-6 flex flex-col gap-6">
      <div class="border-b border-light pb-4 flex flex-col gap-1">
        <h2 class="text-xl font-black text-main">Profile &amp; Anchor Dialect</h2>
        <p class="text-sm text-side">
          Update your display name, avatar, and primary dialectal reference point.
        </p>
      </div>

      <!-- Read-only account identifiers -->
      <div v-if="currentUser" class="grid grid-cols-1 sm:grid-cols-2 gap-4 border border-light bg-ground p-4">
        <div class="flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Username</span>
          <span class="text-sm font-bold text-main">@{{ currentUser.user_name }}</span>
        </div>
        <div class="flex flex-col gap-1">
          <span class="text-xs font-bold text-dull">Email</span>
          <span class="text-sm font-medium text-main break-all">{{ currentUser.email }}</span>
        </div>
      </div>

      <!-- Avatar upload -->
      <div class="flex flex-col sm:flex-row sm:items-center gap-5">
        <div class="w-16 h-16 border border-light bg-light flex items-center justify-center text-lg font-black text-main shrink-0 overflow-hidden">
          <img
            v-if="profileForm.avatar_url"
            :src="profileForm.avatar_url"
            :alt="profileForm.name || currentUser?.name || 'User avatar'"
            class="w-full h-full object-cover"
          />
          <span v-else>
            {{ (profileForm.name || currentUser?.name || "?").charAt(0).toUpperCase() }}
          </span>
        </div>

        <div class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer">
              <Upload class="size-4" />
              <span>{{ isUploadingAvatar ? "Uploading..." : "Upload Avatar" }}</span>
              <input
                type="file"
                accept="image/*"
                class="sr-only"
                :disabled="isUploadingAvatar || isSavingProfile"
                @change="handleAvatarUpload"
              />
            </label>
            <button
              v-if="profileForm.avatar_url"
              type="button"
              class="button-side button--small cursor-pointer"
              :disabled="isUploadingAvatar || isSavingProfile"
              @click="removeAvatar"
            >
              Remove Avatar
            </button>
          </div>
          <p class="text-xs text-dull">
            JPG, PNG, or WebP up to 5 MB.
            <span v-if="hasPendingAvatarChange" class="font-bold text-main">
              Save profile to apply avatar change.
            </span>
          </p>
        </div>
      </div>

      <div
        v-if="avatarError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main"
      >
        {{ avatarError }}
      </div>

      <form class="flex flex-col gap-6" novalidate @submit.prevent="saveProfile">
        <FormField
          id="settings-display-name"
          label="Display name"
          hint="2 to 100 characters."
        >
          <input
            id="settings-display-name"
            v-model="profileForm.name"
            type="text"
            required
            maxlength="100"
            class="field w-full bg-white text-main"
            placeholder="Your full name"
            :disabled="isSavingProfile"
          />
        </FormField>

        <div class="flex flex-col gap-2">
          <span class="text-sm font-bold text-main">Anchor dialect</span>
          <p class="text-xs text-dull">
            Dictionary search and comparative notes prioritize senses from your anchor dialect.
          </p>
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 pt-1" role="radiogroup" aria-label="Anchor dialect">
            <button
              v-for="region in REGIONS"
              :key="region.code"
              type="button"
              role="radio"
              :aria-checked="profileForm.anchor_dialect === region.code"
              class="button--small cursor-pointer"
              :class="profileForm.anchor_dialect === region.code ? 'button-main' : 'button-side'"
              :disabled="isSavingProfile"
              @click="profileForm.anchor_dialect = region.code"
            >
              {{ region.name }}
            </button>
          </div>
        </div>

        <div
          v-if="profileError"
          role="alert"
          class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main"
        >
          {{ profileError }}
        </div>

        <div
          v-if="profileSuccess"
          class="border border-light bg-ground px-4 py-3 flex items-center gap-2 text-sm font-medium text-main"
        >
          <Check class="size-4 shrink-0" />
          <span>{{ profileSuccess }}</span>
        </div>

        <div class="flex justify-end pt-2 border-t border-light">
          <button
            type="submit"
            class="button-main cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
            :disabled="!isProfileValid || isSavingProfile || isUploadingAvatar"
          >
            {{ isSavingProfile ? "Saving..." : "Save Profile" }}
          </button>
        </div>
      </form>
    </section>

    <!-- Section 2: Password -->
    <section class="border border-light bg-white p-6 flex flex-col gap-6">
      <div class="border-b border-light pb-4 flex flex-col gap-1">
        <h2 class="text-xl font-black text-main">Password</h2>
        <p class="text-sm text-side">
          Rotate your account password. Active sessions remain protected against token reuse.
        </p>
      </div>

      <form class="flex flex-col gap-4" novalidate @submit.prevent="submitPasswordChange">
        <FormField id="settings-current-password" label="Current password">
          <input
            id="settings-current-password"
            v-model="passwordForm.current_password"
            type="password"
            required
            autocomplete="current-password"
            class="field w-full bg-white text-main"
            :disabled="isChangingPassword"
          />
        </FormField>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <FormField
            id="settings-new-password"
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
              class="field w-full bg-white text-main"
              :disabled="isChangingPassword"
            />
          </FormField>

          <FormField id="settings-confirm-password" label="Confirm new password">
            <input
              id="settings-confirm-password"
              v-model="passwordForm.confirm_password"
              type="password"
              required
              minlength="8"
              autocomplete="new-password"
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

    <!-- Section 3: Invitation Ticket Redemption (CU04) -->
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
          id="settings-ticket-code"
          label="Ticket code"
          hint="Enter the alphanumeric code issued by an administrator or partner institution."
        >
          <div class="flex flex-col sm:flex-row gap-3">
            <input
              id="settings-ticket-code"
              v-model="ticketCode"
              type="text"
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

    <!-- Section 4: Editorial Access / Apply for Editor (CU02, RN02) -->
    <section class="border border-light bg-white p-6 flex flex-col gap-6">
      <div class="border-b border-light pb-4 flex flex-col gap-1">
        <h2 class="text-xl font-black text-main">Editorial Access</h2>
        <p class="text-sm text-side">
          Apply for lexicographical editor privileges or inspect your existing editorial status.
        </p>
      </div>

      <!-- Privileged status card for Editor / Admin -->
      <div
        v-if="isEditorialRole"
        class="border border-light bg-ground p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
      >
        <div class="flex flex-col gap-2">
          <div class="flex items-center gap-2">
            <span class="badge-main">{{ roleLabel }}</span>
            <span class="text-sm font-bold text-main">Editorial privileges active</span>
          </div>
          <p class="text-sm text-side">
            You can propose new lemmas and regional senses and cast quorum review votes in the Editor Workspace.
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <RouterLink to="/editor" class="button-main button--small">
            Open Editor Workspace →
          </RouterLink>
          <RouterLink
            v-if="currentUser?.role === AccountRole.RoleAdmin"
            to="/admin"
            class="button-side button--small"
          >
            Admin Console
          </RouterLink>
        </div>
      </div>

      <!-- Learner flow: Past requests + Application form -->
      <template v-else>
        <div v-if="isLoadingRequests" class="border border-light bg-ground p-4 text-sm text-dull">
          Loading your editor applications...
        </div>

        <div
          v-else-if="requestsError"
          role="alert"
          class="border border-main bg-ground p-4 flex flex-col items-start gap-3"
        >
          <p class="text-sm font-medium text-main">{{ requestsError }}</p>
          <button
            type="button"
            class="button-side button--small cursor-pointer"
            @click="loadMyEditorRequests"
          >
            Retry
          </button>
        </div>

        <template v-else>
          <div v-if="myRequests.length > 0" class="flex flex-col gap-3">
            <h3 class="section-label !mb-0">Your application history</h3>
            <ul class="border border-light divide-y divide-light">
              <li
                v-for="req in myRequests"
                :key="req.id_request"
                class="p-4 bg-ground flex flex-col gap-2"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <span class="text-sm font-bold text-main">{{ req.institution_name }}</span>
                  <span
                    :class="req.status === RequestStatus.RequestApproved ? 'badge-main' : 'badge-side'"
                  >
                    {{ formatRequestStatus(req.status) }}
                  </span>
                </div>

                <p class="text-xs text-dull">
                  Submitted {{ formatDate(req.created_at) }}
                  <span v-if="req.resolved_at"> · Resolved {{ formatDate(req.resolved_at) }}</span>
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
                    class="inline-flex items-center gap-1 text-xs font-bold text-main underline"
                  >
                    <span>View credentials</span>
                    <ExternalLink class="size-3.5" />
                  </a>
                </div>
                <div v-else-if="isImageDataUrl(req.credentials_url)" class="pt-1">
                  <img
                    :src="req.credentials_url!"
                    alt="Uploaded credentials document"
                    class="max-h-28 w-auto border border-light object-cover"
                  />
                </div>

                <p
                  v-if="req.review_notes"
                  class="text-xs text-side border-l-2 border-main pl-3 mt-1"
                >
                  Review note: {{ req.review_notes }}
                </p>
              </li>
            </ul>
          </div>

          <div
            v-if="applicationSuccess"
            class="border border-light bg-ground px-4 py-3 flex items-center gap-2 text-sm font-medium text-main"
          >
            <Check class="size-4 shrink-0" />
            <span>{{ applicationSuccess }}</span>
          </div>

          <div
            v-if="hasPendingRequest"
            class="border border-light bg-ground p-4 text-sm text-side"
          >
            You already have a pending editor application under review. You can submit a new request only if the current one is resolved without promotion.
          </div>

          <form v-else class="flex flex-col gap-5" novalidate @submit.prevent="submitEditorApplication">
            <FormField
              id="editor-institution"
              label="Institution or academy"
              hint="Affiliated university, language academy, or editorial organization (3 to 150 characters)."
            >
              <input
                id="editor-institution"
                v-model="applicationForm.institution_name"
                type="text"
                required
                maxlength="150"
                placeholder="e.g. Facultad de Filosofía y Letras UNAM"
                class="field w-full bg-white text-main"
                :disabled="isSubmittingApplication"
              />
            </FormField>

            <FormField
              id="editor-justification"
              label="Linguistic &amp; pedagogical justification"
              hint="Explain your background in Hispanic linguistics, teaching, or lexicography (min. 20 characters)."
            >
              <template #action>
                <span class="text-xs text-dull tabular-nums">
                  {{ trimmedJustificationLength }}/20 min
                </span>
              </template>
              <textarea
                id="editor-justification"
                v-model="applicationForm.justification"
                rows="3"
                required
                placeholder="Describe your teaching or philological experience and the regional variants you focus on..."
                class="field !h-auto min-h-24 py-3 w-full bg-white text-main resize-none auto-grow-textarea"
                :disabled="isSubmittingApplication"
              />
            </FormField>

            <div class="flex flex-col gap-3 border border-light bg-ground p-4">
              <div class="flex flex-col gap-1">
                <span class="text-sm font-bold text-main">
                  Academic credentials image (optional)
                </span>
                <p class="text-xs text-side">
                  Upload a clear image of your faculty ID, diploma, or institutional credentials (JPG, PNG, or WebP, max 5 MB).
                </p>
              </div>

              <div class="flex flex-wrap items-center gap-3">
                <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer">
                  <Upload class="size-4" />
                  <span>
                    {{
                      isUploadingCredentials
                        ? "Uploading..."
                        : applicationForm.credentials_url
                          ? "Replace Credentials Image"
                          : "Upload Credentials Image"
                    }}
                  </span>
                  <input
                    id="editor-credentials-file"
                    type="file"
                    accept="image/png,image/jpeg,image/webp"
                    class="sr-only"
                    :disabled="isUploadingCredentials || isSubmittingApplication"
                    @change="handleCredentialsUpload"
                  />
                </label>

                <button
                  v-if="applicationForm.credentials_url"
                  type="button"
                  class="button-side button--small cursor-pointer"
                  :disabled="isSubmittingApplication || isUploadingCredentials"
                  @click="applicationForm.credentials_url = ''"
                >
                  Clear
                </button>
              </div>

              <img
                v-if="
                  isSafeUploadedMediaUrl(applicationForm.credentials_url) ||
                  isImageDataUrl(applicationForm.credentials_url)
                "
                :src="applicationForm.credentials_url"
                alt="Credentials preview"
                class="max-h-36 w-auto border border-light object-cover self-start"
              />

              <div
                v-if="credentialsError"
                role="alert"
                class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
              >
                {{ credentialsError }}
              </div>
            </div>

            <div
              v-if="applicationError"
              role="alert"
              class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main"
            >
              {{ applicationError }}
            </div>

            <div class="flex justify-end pt-2 border-t border-light">
              <button
                type="submit"
                class="button-main cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                :disabled="!isApplicationValid"
              >
                {{ isSubmittingApplication ? "Submitting..." : "Submit Application" }}
              </button>
            </div>
          </form>
        </template>
      </template>
    </section>
  </main>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
