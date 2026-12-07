<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue"
import { Check, Upload } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import { useAuth } from "@/composables/useAuth"
import { REGIONS } from "@/data/regions"

const MAX_IMAGE_BYTES = 5 * 1024 * 1024

const { currentUser, setUser } = useAuth()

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
</script>

<template>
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
        field-id="settings-display-name"
        label="Display name"
        hint="2 to 100 characters."
      >
        <input
          id="settings-display-name"
          v-model="profileForm.name"
          type="text"
          required
          maxlength="100"
          aria-label="Display name"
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
        <fieldset class="border-0 p-0 m-0 grid grid-cols-2 sm:grid-cols-4 gap-2 pt-1" aria-label="Anchor dialect">
          <legend class="sr-only">Anchor dialect</legend>
          <label
            v-for="region in REGIONS"
            :key="region.code"
            class="button--small cursor-pointer text-center inline-flex items-center justify-center"
            :class="profileForm.anchor_dialect === region.code ? 'button-main' : 'button-side'"
          >
            <input
              v-model="profileForm.anchor_dialect"
              type="radio"
              name="anchor-dialect"
              :value="region.code"
              :disabled="isSavingProfile"
              class="sr-only"
            />
            <span>{{ region.name }}</span>
          </label>
        </fieldset>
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
</template>
