<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue"
import { Check, Copy } from "lucide-vue-next"
import { REGIONS } from "@/data/regions"
import type { ArenaParticipant, ArenaRoomState } from "@bindings/palabrario/pkg/models/index.js"

const MAX_PARTICIPANTS = 8

const props = defineProps<{
  roomState: ArenaRoomState
  currentUserId: string | null
  isStarting?: boolean
}>()

const emit = defineEmits<{
  start: []
  leave: []
}>()

const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const isHost = computed(() =>
  Boolean(
    props.currentUserId &&
      props.roomState.participants.some((p) => p.id_user === props.currentUserId && p.is_host),
  ),
)

const hostParticipant = computed<ArenaParticipant | null>(
  () => props.roomState.participants.find((p) => p.is_host) ?? null,
)

function getRegionName(dialectCode?: string | null): string {
  if (!dialectCode) return ""
  const normalized = dialectCode.trim().toUpperCase()
  return REGIONS.find((region) => region.code === normalized)?.name ?? ""
}

async function copyPin() {
  try {
    await navigator.clipboard.writeText(props.roomState.room_code)
    copied.value = true
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch {
    copied.value = false
  }
}

onBeforeUnmount(() => {
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<template>
  <section class="border border-light bg-white p-6 sm:p-8 space-y-8">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div class="space-y-2 min-w-0">
        <p class="section-label !mb-0 tabular-nums">
          Waiting Room · {{ roomState.participants.length }} / {{ MAX_PARTICIPANTS }} players
        </p>
        <h1 class="text-3xl sm:text-4xl font-black text-main tracking-tight">
          {{ roomState.deck_title }}
        </h1>
        <p class="text-sm text-side tabular-nums">
          {{ roomState.total_rounds }} rounds · {{ roomState.round_time_sec }}s per round
        </p>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <span class="badge-side h-10 px-3 text-sm font-black tracking-wider tabular-nums">
          #{{ roomState.room_code }}
        </span>
        <button
          type="button"
          class="button-icon !h-10 !w-10 !min-w-10 cursor-pointer"
          :aria-label="copied ? 'Room PIN copied' : 'Copy room PIN'"
          :title="copied ? 'Copied' : 'Copy PIN'"
          @click="copyPin"
        >
          <Check v-if="copied" class="size-4" />
          <Copy v-else class="size-4" />
        </button>
        <span v-if="copied" class="text-xs font-bold text-main">Copied</span>
      </div>
    </div>

    <div>
      <h2 class="section-label">Players</h2>
      <div class="border border-light divide-y divide-light bg-white">
        <div
          v-for="(participant, index) in roomState.participants"
          :key="participant.id_user"
          class="flex items-center justify-between gap-4 px-4 py-3"
        >
          <div class="flex items-center gap-3 min-w-0">
            <span class="w-6 text-xs font-bold text-dull tabular-nums shrink-0">
              {{ String(index + 1).padStart(2, "0") }}
            </span>
            <div class="min-w-0">
              <p class="text-sm font-bold text-main truncate">
                @{{ participant.user_name }}
                <span v-if="participant.id_user === currentUserId" class="font-normal text-dull">
                  (you)
                </span>
              </p>
              <p v-if="participant.name" class="text-xs text-dull truncate">
                {{ participant.name }}
              </p>
            </div>
            <span v-if="getRegionName(participant.dialect_code)" class="badge-side shrink-0">
              {{ getRegionName(participant.dialect_code) }}
            </span>
            <span v-if="participant.is_host" class="badge-side shrink-0">
              Host
            </span>
          </div>

          <span
            class="text-xs font-medium shrink-0"
            :class="participant.is_ready ? 'text-main' : 'text-dull'"
          >
            {{ participant.is_ready ? "Ready" : "Reconnecting..." }}
          </span>
        </div>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-4 pt-2 border-t border-light">
      <button
        type="button"
        class="button-side--light cursor-pointer"
        @click="emit('leave')"
      >
        Leave Room
      </button>

      <button
        v-if="isHost"
        type="button"
        class="button-main cursor-pointer"
        :disabled="isStarting"
        @click="emit('start')"
      >
        {{ isStarting ? "Starting..." : "Start Match" }}
      </button>
      <p v-else class="text-sm text-side">
        <template v-if="hostParticipant">
          Waiting for @{{ hostParticipant.user_name }} to start...
        </template>
        <template v-else>
          Waiting for host to start...
        </template>
      </p>
    </div>
  </section>
</template>
