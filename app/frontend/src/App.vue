<script setup lang="ts">
import { computed } from "vue"
import { RouterView } from "vue-router"
import WindowBar from "@/components/WindowBar.vue"
import { isWailsRuntime } from "@/api/config"

const showWindowBar = computed(() => isWailsRuntime())
</script>

<template>
  <div
    class="min-h-screen w-full flex flex-col text-main"
    :class="{ 'pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)]': !showWindowBar }"
  >
    <WindowBar v-if="showWindowBar" />
    <div class="flex-1 flex flex-col">
      <RouterView />
    </div>
  </div>
</template>
