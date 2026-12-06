<script setup lang="ts">
import { computed } from "vue"
import SettingsEditorialSection from "@/components/settings/SettingsEditorialSection.vue"
import SettingsProfileSection from "@/components/settings/SettingsProfileSection.vue"
import SettingsSecuritySection from "@/components/settings/SettingsSecuritySection.vue"
import SettingsTicketsSection from "@/components/settings/SettingsTicketsSection.vue"
import { useAuth } from "@/composables/useAuth"
import { AccountRole } from "@bindings/palabrario/pkg/models/index.js"

const { currentUser } = useAuth()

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

    <SettingsProfileSection />
    <SettingsSecuritySection />
    <SettingsTicketsSection />
    <SettingsEditorialSection />
  </main>
</template>
