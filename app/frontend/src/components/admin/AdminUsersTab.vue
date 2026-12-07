<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue"
import { api } from "@/api"
import { REGIONS } from "@/data/regions"
import { AccountRole, type UserProfile } from "@bindings/palabrario/pkg/models/index.js"

type RoleFilter = AccountRole.RoleLearner | AccountRole.RoleEditor | AccountRole.RoleAdmin | ""

const searchQuery = ref("")
const roleFilter = ref<RoleFilter>("")
const users = ref<UserProfile[]>([])
const isLoading = ref(true)
const errorMessage = ref<string | null>(null)
const actionError = ref<string | null>(null)
const noticeMessage = ref<string | null>(null)
const busyUserId = ref<string | null>(null)

let requestSeq = 0
let searchTimeout: ReturnType<typeof setTimeout> | null = null

const roleFilterOptions: Array<{ value: RoleFilter; label: string }> = [
  { value: "", label: "All" },
  { value: AccountRole.RoleLearner, label: "Learner" },
  { value: AccountRole.RoleEditor, label: "Editor" },
  { value: AccountRole.RoleAdmin, label: "Admin" },
]

const roleOptions: Array<{ value: AccountRole; label: string }> = [
  { value: AccountRole.RoleLearner, label: "Learner" },
  { value: AccountRole.RoleEditor, label: "Editor" },
  { value: AccountRole.RoleAdmin, label: "Admin" },
]

function formatRegionName(code?: string | null): string {
  if (!code) return "Pan-Hispanic"
  const found = REGIONS.find((r) => r.code.toUpperCase() === code.toUpperCase())
  return found ? found.name : "Pan-Hispanic"
}

function formatRoleLabel(role: AccountRole): string {
  switch (role) {
    case AccountRole.RoleAdmin:
      return "Admin"
    case AccountRole.RoleEditor:
      return "Editor"
    case AccountRole.RoleLearner:
      return "Learner"
    default:
      return "Learner"
  }
}

function extractErrorMessage(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message) {
    if (err.message.includes("LAST_ADMIN_PROTECTED")) {
      return "Cannot demote or suspend the only active administrator."
    }
    return err.message
  }
  return fallback
}

async function loadUsers() {
  const currentSeq = ++requestSeq
  isLoading.value = true
  errorMessage.value = null
  try {
    const items = await api.governance.listUsers(
      searchQuery.value.trim() || undefined,
      roleFilter.value || undefined,
      50,
      0,
    )
    if (currentSeq !== requestSeq) return
    users.value = items ?? []
  } catch (err) {
    if (currentSeq !== requestSeq) return
    errorMessage.value = extractErrorMessage(err, "Unable to load users.")
  } finally {
    if (currentSeq === requestSeq) {
      isLoading.value = false
    }
  }
}

watch(roleFilter, () => {
  onMounted(() => {
  void loadUsers()
})
})

watch(searchQuery, () => {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    onMounted(() => {
  void loadUsers()
})
  }, 200)
})

onBeforeUnmount(() => {
  if (searchTimeout) clearTimeout(searchTimeout)
})

onMounted(() => {
  void loadUsers()
})

async function handleRoleChange(user: UserProfile, event: Event) {
  const select = event.target as HTMLSelectElement
  const nextRole = select.value as AccountRole
  if (nextRole === user.role || busyUserId.value) {
    select.value = user.role
    return
  }

  busyUserId.value = user.id_user
  actionError.value = null
  noticeMessage.value = null
  try {
    const updated = await api.governance.updateUserRoleOrStatus(user.id_user, {
      role: nextRole,
    })
    users.value = users.value.map((item) =>
      item.id_user === user.id_user ? updated : item,
    )
    noticeMessage.value = `Updated @${user.user_name} role to ${formatRoleLabel(updated.role)}.`
  } catch (err) {
    select.value = user.role
    actionError.value = extractErrorMessage(err, "Unable to update user role.")
  } finally {
    busyUserId.value = null
  }
}

async function handleStatusChange(user: UserProfile, isActive: boolean) {
  if (busyUserId.value) return
  busyUserId.value = user.id_user
  actionError.value = null
  noticeMessage.value = null
  try {
    const updated = await api.governance.updateUserRoleOrStatus(user.id_user, {
      is_active: isActive,
    })
    users.value = users.value.map((item) =>
      item.id_user === user.id_user ? updated : item,
    )
    noticeMessage.value = isActive
      ? `Reactivated @${user.user_name}.`
      : `Suspended @${user.user_name}.`
  } catch (err) {
    actionError.value = extractErrorMessage(
      err,
      isActive ? "Unable to reactivate user." : "Unable to suspend user.",
    )
  } finally {
    busyUserId.value = null
  }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <div
      v-if="actionError"
      role="alert"
      class="border border-main bg-white px-4 py-3 flex items-center justify-between gap-4 rounded-none"
    >
      <p class="text-sm font-medium text-main">{{ actionError }}</p>
      <button
        type="button"
        class="text-xs font-bold text-dull underline bg-transparent"
        @click="actionError = null"
      >
        Dismiss
      </button>
    </div>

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

    <div class="flex flex-col gap-6">
      <input
        v-model="searchQuery"
        type="search"
        class="field w-full sm:max-w-sm bg-white"
        aria-label="Search users"
        placeholder="Search by name, username, or email..."
      />

      <fieldset
        class="border-t-0 border-l-0 border-r-0 border-b border-light p-0 m-0 flex flex-wrap gap-6"
        aria-label="Filter users by role"
      >
        <button
          v-for="option in roleFilterOptions"
          :key="option.value || 'all'"
          type="button"
          class="bg-transparent rounded-none pb-2.5 -mb-px text-sm transition-colors"
          :class="
            roleFilter === option.value
              ? 'border-b-2 border-main font-bold text-main'
              : 'border-b-2 border-transparent text-dull hover:text-main font-medium'
          "
          :aria-pressed="roleFilter === option.value"
          @click="roleFilter = option.value"
        >
          {{ option.label }}
        </button>
      </fieldset>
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
      <button type="button" class="button-side button--small w-fit" @click="loadUsers">
        Retry
      </button>
    </div>

    <div
      v-else-if="users.length === 0"
      class="border border-light bg-white p-8 text-center flex flex-col items-center gap-2 rounded-none"
    >
      <p class="text-base font-bold text-main">No users match your search.</p>
      <p class="text-sm text-dull">
        Try clearing the search query or switching the role filter.
      </p>
    </div>

    <ul v-else class="bg-white border border-light rounded-none divide-y divide-light">
      <li
        v-for="user in users"
        :key="user.id_user"
        class="p-6 sm:p-8 flex flex-col md:flex-row md:items-center justify-between gap-4"
      >
        <div class="flex flex-col gap-1.5 min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-base font-bold text-main">{{ user.name }}</span>
            <span class="text-xs font-medium text-dull">@{{ user.user_name }}</span>
            <span class="badge-side">{{ formatRegionName(user.anchor_dialect) }}</span>
          </div>
          <p class="text-xs text-dull truncate">{{ user.email }}</p>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <label class="sr-only" :for="`role-select-${user.id_user}`">
            Role for {{ user.user_name }}
          </label>
          <select
            :id="`role-select-${user.id_user}`"
            :value="user.role"
            :disabled="busyUserId === user.id_user"
            class="field !h-10 text-sm bg-white"
            @change="handleRoleChange(user, $event)"
          >
            <option
              v-for="option in roleOptions"
              :key="option.value"
              :value="option.value"
            >
              {{ option.label }}
            </option>
          </select>

          <button
            type="button"
            class="button-side button--small bg-white"
            :disabled="busyUserId === user.id_user"
            @click="handleStatusChange(user, false)"
          >
            Suspend
          </button>
          <button
            type="button"
            class="button-side button--small bg-white"
            :disabled="busyUserId === user.id_user"
            @click="handleStatusChange(user, true)"
          >
            Reactivate
          </button>
        </div>
      </li>
    </ul>
  </div>
</template>
