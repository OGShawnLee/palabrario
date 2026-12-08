<script setup lang="ts">
import { computed } from "vue"
import {
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from "reka-ui"
import { X } from "lucide-vue-next"
import AppDialogOverlay from "./AppDialogOverlay.vue"

type DialogSize = "sm" | "md" | "lg" | "xl" | "2xl"

const SIZE_CLASSES: Record<DialogSize, string> = {
  sm: "max-w-sm",
  md: "max-w-lg",
  lg: "max-w-2xl",
  xl: "max-w-4xl",
  "2xl": "max-w-5xl",
}

const open = defineModel<boolean>("open", { default: false })

const props = withDefaults(
  defineProps<{
    title: string
    description?: string
    /** Preset size or a custom max-width class (e.g. "max-w-3xl"). */
    size?: DialogSize | (string & {})
  }>(),
  { size: "md" },
)

const sizeClass = computed(() => SIZE_CLASSES[props.size as DialogSize] ?? props.size)
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogPortal>
      <AppDialogOverlay />
      <div
        class="pointer-events-none fixed inset-0 z-50 flex h-dvh items-center justify-center px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))]"
      >
        <DialogContent
          class="pointer-events-auto flex max-h-full w-full flex-col rounded-none border border-light bg-white shadow-2xl"
          :class="sizeClass"
        >
          <div class="header shrink-0">
            <DialogTitle class="font-bold text-main text-base sm:text-lg">{{ title }}</DialogTitle>
            <DialogClose
              class="button-icon flex items-center justify-center cursor-pointer"
              aria-label="Close"
            >
              <X class="size-5" />
            </DialogClose>
          </div>
          <DialogDescription v-if="description" class="sr-only">{{ description }}</DialogDescription>
          <div class="min-h-0 overflow-y-auto p-4 md:max-h-[85vh]">
            <slot />
          </div>
        </DialogContent>
      </div>
    </DialogPortal>
  </DialogRoot>
</template>
