<script setup lang="ts">
import { ref } from "vue"
import AdminEditorRequestsTab from "@/components/admin/AdminEditorRequestsTab.vue"
import AdminReportsTab from "@/components/admin/AdminReportsTab.vue"
import AdminTicketsTab from "@/components/admin/AdminTicketsTab.vue"
import AdminUsersTab from "@/components/admin/AdminUsersTab.vue"

type AdminTab = "reports" | "editor-requests" | "users" | "tickets"

const activeTab = ref<AdminTab>("reports")

const tabs: Array<{ id: AdminTab; label: string }> = [
  { id: "reports", label: "Reports" },
  { id: "editor-requests", label: "Editor Requests" },
  { id: "users", label: "Users & Access" },
  { id: "tickets", label: "Invitation Tickets" },
]
</script>

<template>
  <main class="max-w-6xl w-full mx-auto px-4 pb-16 flex flex-col gap-6">
    <header class="pt-4 pb-6 border-b border-light flex flex-col gap-2">
      <p class="section-label !mb-0">Platform governance</p>
      <h1 class="text-3xl sm:text-4xl font-black tracking-tight text-main">
        Admin Console
      </h1>
      <p class="text-sm text-side max-w-2xl">
        Moderate community content reports, review editor promotion requests, manage user roles and access, and issue institutional invitation tickets.
      </p>
    </header>

    <div
      class="flex flex-wrap gap-2 border-b border-light pb-4"
      role="tablist"
      aria-label="Admin governance sections"
    >
      <button
        v-for="tab in tabs"
        :key="tab.id"
        type="button"
        role="tab"
        :aria-selected="activeTab === tab.id"
        class="button--small"
        :class="activeTab === tab.id ? 'button-main' : 'button-side'"
        @click="activeTab = tab.id"
      >
        {{ tab.label }}
      </button>
    </div>

    <section v-if="activeTab === 'reports'">
      <AdminReportsTab />
    </section>

    <section v-else-if="activeTab === 'editor-requests'">
      <AdminEditorRequestsTab />
    </section>

    <section v-else-if="activeTab === 'users'">
      <AdminUsersTab />
    </section>

    <section v-else>
      <AdminTicketsTab />
    </section>
  </main>
</template>
