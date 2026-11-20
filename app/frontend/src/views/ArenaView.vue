<script setup lang="ts">
import { ref } from "vue"
import { RouterLink, useRouter } from "vue-router"
import { api } from "@/api"
import CreateMatchDialog from "@/components/arena/CreateMatchDialog.vue"
import JoinMatchDialog from "@/components/arena/JoinMatchDialog.vue"
import PublicRoomsTable from "@/components/arena/PublicRoomsTable.vue"
import { useAuth } from "@/composables/useAuth"
import type { MatchPackage } from "@bindings/palabrario/pkg/models/index.js"

const PIN_LENGTH = 6

const router = useRouter()
const { isAuthenticated } = useAuth()

const isJoining = ref(false)
const errorMessage = ref("")
const isCreateOpen = ref(false)
const isJoinOpen = ref(false)
const table = ref<InstanceType<typeof PublicRoomsTable> | null>(null)

function handleCreateRoom() {
  if (!isAuthenticated.value) {
    void router.push({ name: "sign-in", query: { redirect: "/arena" } })
    return
  }
  isCreateOpen.value = true
}

async function join(roomCode: string) {
  const code = roomCode.trim().replace(/^#/, "").toUpperCase()
  if (code.length !== PIN_LENGTH || isJoining.value) return
  if (!isAuthenticated.value) {
    void router.push({ name: "sign-in", query: { redirect: `/arena/room/${code}` } })
    return
  }
  isJoining.value = true
  errorMessage.value = ""
  try {
    await api.arena.joinMatch(code)
    void router.push({ name: "arena-room", params: { roomCode: code } })
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : "Could not join the room."
  } finally {
    isJoining.value = false
  }
}

function onJoined(match: MatchPackage) {
  errorMessage.value = ""
  void router.push({ name: "arena-room", params: { roomCode: match.room_code } })
}

function onCreated(match: MatchPackage) {
  errorMessage.value = ""
  void router.push({ name: "arena-room", params: { roomCode: match.room_code } })
}
</script>

<template>
  <main class="flex-1 w-full max-w-6xl mx-auto px-4 pt-10 pb-20">
    <h1 class="text-3xl sm:text-4xl font-black text-main tracking-tight">Multiplayer Arena</h1>
    <p class="text-sm sm:text-base text-side mt-1">
      Compete in real-time with up to 8 players in definition and image rounds.
    </p>

    <div class="mt-8 mb-10 flex flex-wrap items-center gap-3">
      <button type="button" class="button-main" @click="handleCreateRoom">
        Create Room
      </button>
      <button type="button" class="button-side" @click="isJoinOpen = true">
        Join with PIN
      </button>
      <RouterLink to="/arena/history" class="text-sm font-medium text-side underline sm:ml-auto">
        Match History →
      </RouterLink>
    </div>

    <p v-if="errorMessage" class="mb-6 text-sm text-main border border-main p-3" role="alert">
      {{ errorMessage }}
    </p>

    <PublicRoomsTable ref="table" @join="join" />
    <JoinMatchDialog v-model:open="isJoinOpen" @joined="onJoined" />
    <CreateMatchDialog v-model:open="isCreateOpen" @created="onCreated" />
  </main>
</template>
