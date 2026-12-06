<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue"
import AppDialog from "@/components/ui/AppDialog.vue"

const open = defineModel<boolean>("open", { default: false })

const props = defineProps<{
  file: File | null
}>()

const emit = defineEmits<{
  cropped: [payload: { filename: string; bytes: number[] }]
}>()

const viewportRef = ref<HTMLElement | null>(null)
const imageRef = ref<HTMLImageElement | null>(null)

const objectUrl = ref<string | null>(null)
const naturalWidth = ref(0)
const naturalHeight = ref(0)
const viewportWidth = ref(480)
const viewportHeight = ref(270)

const zoom = ref(1)
const offsetX = ref(0)
const offsetY = ref(0)

const isDragging = ref(false)
const activePointerId = ref<number | null>(null)
const dragStartX = ref(0)
const dragStartY = ref(0)
const dragOriginOffsetX = ref(0)
const dragOriginOffsetY = ref(0)

const isProcessing = ref(false)
const decodeError = ref<string | null>(null)

function revokeObjectUrl() {
  if (objectUrl.value) {
    URL.revokeObjectURL(objectUrl.value)
    objectUrl.value = null
  }
}

function measureViewport() {
  const el = viewportRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  if (rect.width > 0 && rect.height > 0) {
    viewportWidth.value = rect.width
    viewportHeight.value = rect.height
  }
}

const baseScale = computed(() => {
  if (naturalWidth.value <= 0 || naturalHeight.value <= 0) return 1
  return Math.max(
    viewportWidth.value / naturalWidth.value,
    viewportHeight.value / naturalHeight.value,
  )
})

const totalScale = computed(() => baseScale.value * zoom.value)
const displayWidth = computed(() => naturalWidth.value * totalScale.value)
const displayHeight = computed(() => naturalHeight.value * totalScale.value)

function clampOffsets(nextX: number, nextY: number): { x: number; y: number } {
  const maxX = Math.max(0, (displayWidth.value - viewportWidth.value) / 2)
  const maxY = Math.max(0, (displayHeight.value - viewportHeight.value) / 2)
  return {
    x: Math.min(maxX, Math.max(-maxX, nextX)),
    y: Math.min(maxY, Math.max(-maxY, nextY)),
  }
}

const imageStyle = computed(() => {
  if (naturalWidth.value <= 0 || naturalHeight.value <= 0) {
    return { opacity: "0" }
  }
  return {
    width: `${displayWidth.value}px`,
    height: `${displayHeight.value}px`,
    left: "50%",
    top: "50%",
    transform: `translate(calc(-50% + ${offsetX.value}px), calc(-50% + ${offsetY.value}px))`,
  }
})

function resetTransform() {
  zoom.value = 1
  offsetX.value = 0
  offsetY.value = 0
}

watch(
  () => [open.value, props.file] as const,
  ([isOpen, file]) => {
    revokeObjectUrl()
    naturalWidth.value = 0
    naturalHeight.value = 0
    decodeError.value = null
    isDragging.value = false
    activePointerId.value = null
    resetTransform()

    if (isOpen && file) {
      objectUrl.value = URL.createObjectURL(file)
    }
  },
  { immediate: true },
)

watch(zoom, () => {
  const clamped = clampOffsets(offsetX.value, offsetY.value)
  offsetX.value = clamped.x
  offsetY.value = clamped.y
})

onBeforeUnmount(() => {
  revokeObjectUrl()
})

function handleImageLoad() {
  const img = imageRef.value
  if (!img || img.naturalWidth <= 0 || img.naturalHeight <= 0) {
    decodeError.value = "Unable to decode the selected image."
    return
  }
  measureViewport()
  naturalWidth.value = img.naturalWidth
  naturalHeight.value = img.naturalHeight
  resetTransform()
}

function handleImageError() {
  decodeError.value = "Unable to decode the selected image. Please choose a valid PNG, JPEG, or WebP file."
}

function handlePointerDown(event: PointerEvent) {
  if (naturalWidth.value <= 0 || decodeError.value || isProcessing.value) return
  const target = event.currentTarget as HTMLElement | null
  target?.setPointerCapture(event.pointerId)
  activePointerId.value = event.pointerId
  isDragging.value = true
  dragStartX.value = event.clientX
  dragStartY.value = event.clientY
  dragOriginOffsetX.value = offsetX.value
  dragOriginOffsetY.value = offsetY.value
}

function handlePointerMove(event: PointerEvent) {
  if (!isDragging.value || activePointerId.value !== event.pointerId) return
  const dx = event.clientX - dragStartX.value
  const dy = event.clientY - dragStartY.value
  const clamped = clampOffsets(dragOriginOffsetX.value + dx, dragOriginOffsetY.value + dy)
  offsetX.value = clamped.x
  offsetY.value = clamped.y
}

function handlePointerUp(event: PointerEvent) {
  if (activePointerId.value !== event.pointerId) return
  const target = event.currentTarget as HTMLElement | null
  if (target?.hasPointerCapture(event.pointerId)) {
    target.releasePointerCapture(event.pointerId)
  }
  isDragging.value = false
  activePointerId.value = null
}

async function handleCropAndUpload() {
  const img = imageRef.value
  const file = props.file
  if (!img || !file || naturalWidth.value <= 0 || isProcessing.value) return

  measureViewport()
  isProcessing.value = true
  decodeError.value = null

  try {
    const scale = totalScale.value
    const imgLeft = viewportWidth.value / 2 - displayWidth.value / 2 + offsetX.value
    const imgTop = viewportHeight.value / 2 - displayHeight.value / 2 + offsetY.value

    const rawSx = -imgLeft / scale
    const rawSy = -imgTop / scale
    const rawSw = viewportWidth.value / scale
    const rawSh = viewportHeight.value / scale

    const sx = Math.max(0, Math.min(naturalWidth.value - 1, rawSx))
    const sy = Math.max(0, Math.min(naturalHeight.value - 1, rawSy))
    const sw = Math.max(1, Math.min(naturalWidth.value - sx, rawSw))
    const sh = Math.max(1, Math.min(naturalHeight.value - sy, rawSh))

    let outW = 800
    let outH = 450
    if (sw <= 800 && sh <= 450) {
      outW = Math.max(1, Math.round(sw))
      outH = Math.max(1, Math.round((outW * 9) / 16))
    }

    const canvas = document.createElement("canvas")
    canvas.width = outW
    canvas.height = outH
    const ctx = canvas.getContext("2d")
    if (!ctx) {
      throw new Error("Canvas 2D context is unavailable.")
    }

    ctx.drawImage(img, sx, sy, sw, sh, 0, 0, outW, outH)

    const isPng = file.type === "image/png" || file.name.toLowerCase().endsWith(".png")
    const mime = isPng ? "image/png" : "image/jpeg"
    const blob = await new Promise<Blob>((resolve, reject) => {
      canvas.toBlob(
        (result) => {
          if (result) resolve(result)
          else reject(new Error("Failed to export cropped image."))
        },
        mime,
        isPng ? undefined : 0.9,
      )
    })

    const buffer = await blob.arrayBuffer()
    const bytes = Array.from(new Uint8Array(buffer))
    const baseName = file.name.replace(/\.[^.]+$/, "") || "cropped-image"
    const ext = isPng ? "png" : "jpg"

    emit("cropped", {
      filename: `${baseName}.${ext}`,
      bytes,
    })
    open.value = false
  } catch (err) {
    decodeError.value =
      err instanceof Error && err.message ? err.message : "Unable to crop image."
  } finally {
    isProcessing.value = false
  }
}
</script>

<template>
  <AppDialog
    v-model:open="open"
    title="Crop Image (16:9)"
    description="Drag to pan and use the zoom slider to frame your image in 16:9 before uploading."
    size="md"
  >
    <div class="flex flex-col gap-4">
      <p class="text-xs text-dull">
        Drag the image to frame the subject. Dictionary and Arena previews display in 16:9.
      </p>

      <div
        ref="viewportRef"
        class="relative w-full aspect-video overflow-hidden border border-main bg-ground rounded-none touch-none select-none cursor-grab active:cursor-grabbing"
        @pointerdown="handlePointerDown"
        @pointermove="handlePointerMove"
        @pointerup="handlePointerUp"
        @pointercancel="handlePointerUp"
      >
        <img
          v-if="objectUrl"
          ref="imageRef"
          :src="objectUrl"
          alt="Crop preview"
          draggable="false"
          class="absolute max-w-none max-h-none pointer-events-none select-none"
          :style="imageStyle"
          @load="handleImageLoad"
          @error="handleImageError"
        />
        <div
          aria-hidden="true"
          class="pointer-events-none absolute inset-0 border border-main/20"
        />
      </div>

      <div class="flex items-center gap-3">
        <label for="crop-zoom-slider" class="text-xs font-bold text-main shrink-0">
          Zoom
        </label>
        <input
          id="crop-zoom-slider"
          v-model.number="zoom"
          type="range"
          min="1"
          max="3"
          step="0.05"
          class="w-full accent-black cursor-pointer"
          :disabled="naturalWidth <= 0 || isProcessing"
        />
        <span class="text-xs font-mono text-dull tabular-nums w-12 text-right">
          {{ zoom.toFixed(2) }}×
        </span>
        <button
          type="button"
          class="button-side button--small cursor-pointer shrink-0"
          :disabled="naturalWidth <= 0 || isProcessing"
          @click="resetTransform"
        >
          Reset
        </button>
      </div>

      <div
        v-if="decodeError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
      >
        {{ decodeError }}
      </div>

      <div class="flex items-center justify-end gap-3 pt-2 border-t border-light">
        <button
          type="button"
          class="button-side button--small cursor-pointer"
          :disabled="isProcessing"
          @click="open = false"
        >
          Cancel
        </button>
        <button
          type="button"
          class="button-main button--small cursor-pointer"
          :disabled="naturalWidth <= 0 || Boolean(decodeError) || isProcessing"
          @click="handleCropAndUpload"
        >
          {{ isProcessing ? "Processing..." : "Crop & Upload" }}
        </button>
      </div>
    </div>
  </AppDialog>
</template>
