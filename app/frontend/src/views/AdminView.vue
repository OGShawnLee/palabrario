<script setup lang="ts">
import { computed, ref } from "vue"
import AdminEditorRequestsTab from "@/components/admin/AdminEditorRequestsTab.vue"
import AdminReportsTab from "@/components/admin/AdminReportsTab.vue"
import AdminTicketsTab from "@/components/admin/AdminTicketsTab.vue"
import AdminUsersTab from "@/components/admin/AdminUsersTab.vue"

type AdminTab = "reports" | "editor-requests" | "users" | "tickets"

interface TabMeta {
  id: AdminTab
  num: string
  label: string
  subtitle: string
}

const activeTab = ref<AdminTab>("reports")

const tabs: TabMeta[] = [
  { id: "reports", num: "01", label: "Reports", subtitle: "Content moderation" },
  {
    id: "editor-requests",
    num: "02",
    label: "Editor Requests",
    subtitle: "Editor promotion review",
  },
  { id: "users", num: "03", label: "Users & Access", subtitle: "Role & access directory" },
  {
    id: "tickets",
    num: "04",
    label: "Invitation Tickets",
    subtitle: "Institutional invitations",
  },
]

const currentTab = computed(
  () => tabs.find((tab) => tab.id === activeTab.value) ?? tabs[0],
)
</script>

<template>
  <main class="max-w-6xl w-full mx-auto px-4 pt-6 pb-20">
    <!-- Mobile navigation -->
    <div class="lg:hidden mb-6 flex flex-col gap-3">
      <div
        class="overflow-x-auto flex gap-6 border-b border-light pb-0"
        role="tablist"
        aria-label="Admin governance sections"
      >
        <button
          v-for="tab in tabs"
          :key="`mobile-${tab.id}`"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab.id"
          class="shrink-0 flex flex-col items-start gap-0.5 pb-2.5 border-b-2 -mb-px bg-transparent rounded-none text-left transition-colors"
          :class="
            activeTab === tab.id
              ? 'border-main text-main font-bold'
              : 'border-transparent text-dull hover:text-main font-medium'
          "
          @click="activeTab = tab.id"
        >
          <span class="text-xs font-medium tabular-nums text-dull">{{ tab.num }}</span>
          <span class="text-sm whitespace-nowrap">{{ tab.label }}</span>
        </button>
      </div>
    </div>

    <div class="lg:grid lg:grid-cols-[220px_1fr] lg:gap-10 items-start">
      <!-- Desktop left rail -->
      <aside class="hidden lg:flex flex-col sticky top-6">
        <p class="text-xs font-bold text-dull tracking-wide mb-4">Governance Navigation</p>

        <div
          class="flex flex-col border-t border-light"
          role="tablist"
          aria-label="Admin governance sections"
          aria-orientation="vertical"
        >
          <button
            v-for="tab in tabs"
            :key="`desktop-${tab.id}`"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.id"
            class="w-full flex items-center gap-3 px-3 py-3 text-sm text-left border-b border-light rounded-none transition-colors"
            :class="
              activeTab === tab.id
                ? 'bg-white border-l-2 border-l-main font-bold text-main'
                : 'bg-transparent border-l-2 border-l-transparent text-[#525252] hover:text-main font-medium'
            "
            @click="activeTab = tab.id"
          >
            <span class="text-xs tabular-nums text-dull">{{ tab.num }}</span>
            <span>{{ tab.label }}</span>
          </button>
        </div>
      </aside>

      <!-- Main dossier column -->
      <div class="min-w-0 flex flex-col gap-6">
        <header class="pb-5 border-b border-light flex flex-col gap-2">
          <div class="flex flex-wrap items-center justify-between gap-2 text-xs font-bold text-dull">
            <span class="tabular-nums">{{ currentTab.num }} / {{ currentTab.label }}</span>
            <span>{{ currentTab.subtitle }}</span>
          </div>
          <div class="flex items-end justify-between gap-4">
            <h1 class="text-4xl sm:text-5xl font-black tracking-tight text-main leading-tight">
              Governance Dossier
            </h1>
            <span
              aria-hidden="true"
              class="text-4xl sm:text-5xl font-bold text-dull tabular-nums leading-none shrink-0"
            >
              {{ currentTab.num }}
            </span>
          </div>
        </header>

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
      </div>
    </div>
  </main>
</template>
