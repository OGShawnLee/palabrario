<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Search, Upload } from "lucide-vue-next"
import { api } from "@/api"
import ImageCropDialog from "@/components/ui/ImageCropDialog.vue"
import type { SemanticConcept } from "@bindings/palabrario/pkg/models/index.js"

const MAX_IMAGE_BYTES = 5 * 1024 * 1024

const props = defineProps<{
  open: boolean
  mode: "edit" | "create"
  senseId: number | null
  savedImageUrl: string | null
  isSaving: boolean
  isBusy: boolean
  isUploadingImage: boolean
  isMutatingConcept: boolean
  isCreatingConcept: boolean
}>()

const emit = defineEmits<{
  saved: []
  "operation-change": [
    operation: "idle" | "uploading-image" | "mutating-concept" | "creating-concept",
  ]
}>()

const imageUrl = defineModel<string>("imageUrl", { required: true })
const imageRemoved = defineModel<boolean>("imageRemoved", { required: true })
const selectedConceptIds = defineModel<number[]>("selectedConceptIds", { required: true })

const mediaError = ref<string | null>(null)
const cropDialogOpen = ref(false)
const pendingCropFile = ref<File | null>(null)

const concepts = ref<SemanticConcept[]>([])
const conceptCatalog = ref<Record<number, SemanticConcept>>({})
const conceptSearch = ref("")
const isLoadingConcepts = ref(false)
const conceptError = ref<string | null>(null)
const showNewConceptForm = ref(false)
const newConceptKey = ref("")
const newConceptDesc = ref("")

const linkedConcepts = computed(() =>
  selectedConceptIds.value.map((id) => {
    const found = conceptCatalog.value[id]
    return (
      found ?? {
        id_concept: id,
        concept_key: `#${id}`,
        universal_description: "",
        linked_senses_count: 0,
      }
    )
  }),
)

const availableConcepts = computed(() =>
  concepts.value.filter((c) => !selectedConceptIds.value.includes(c.id_concept)),
)

async function loadConcepts(query = "") {
  isLoadingConcepts.value = true
  conceptError.value = null
  try {
    const loaded = (await api.dictionary.listConcepts(query.trim())) ?? []
    concepts.value = loaded
    const nextCatalog = { ...conceptCatalog.value }
    for (const item of loaded) {
      nextCatalog[item.id_concept] = item
    }
    conceptCatalog.value = nextCatalog
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to load semantic concepts."
  } finally {
    isLoadingConcepts.value = false
  }
}

watch(
  () => [props.open, props.mode, props.senseId] as const,
  ([isOpen, mode, senseId], prev) => {
    if (!isOpen) return
    const wasOpen = prev?.[0] ?? false
    const modeChanged = prev ? prev[1] !== mode : true
    const senseChanged = prev ? prev[2] !== senseId : true
    if (!wasOpen || modeChanged || senseChanged) {
      mediaError.value = null
      conceptError.value = null
      showNewConceptForm.value = false
      newConceptKey.value = ""
      newConceptDesc.value = ""
      conceptSearch.value = ""
      void loadConcepts()
    }
  },
  { immediate: true },
)

async function handleToggleConcept(conceptId: number) {
  if (props.mode === "create") {
    if (selectedConceptIds.value.includes(conceptId)) {
      selectedConceptIds.value = selectedConceptIds.value.filter((id) => id !== conceptId)
    } else {
      selectedConceptIds.value = [...selectedConceptIds.value, conceptId]
    }
    return
  }

  if (props.senseId === null || props.isBusy) return
  emit("operation-change", "mutating-concept")
  conceptError.value = null
  const isLinked = selectedConceptIds.value.includes(conceptId)
  try {
    if (isLinked) {
      await api.dictionary.unlinkSenseFromConcept(props.senseId, conceptId)
      selectedConceptIds.value = selectedConceptIds.value.filter((id) => id !== conceptId)
    } else {
      await api.dictionary.linkSenseToConcept(props.senseId, conceptId)
      selectedConceptIds.value = [...selectedConceptIds.value, conceptId]
    }
    emit("saved")
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to update concept link."
  } finally {
    emit("operation-change", "idle")
  }
}

async function handleCreateConcept() {
  if (props.isBusy) return
  const key = newConceptKey.value.trim()
  const desc = newConceptDesc.value.trim()
  if (!key || !desc) {
    conceptError.value = "Concept key and description are required."
    return
  }
  emit("operation-change", "creating-concept")
  conceptError.value = null
  try {
    const created = await api.dictionary.createConcept({
      concept_key: key,
      universal_description: desc,
    })
    concepts.value = [created, ...concepts.value]
    conceptCatalog.value = { ...conceptCatalog.value, [created.id_concept]: created }
    newConceptKey.value = ""
    newConceptDesc.value = ""
    showNewConceptForm.value = false
    if (props.mode === "create") {
      selectedConceptIds.value = [...selectedConceptIds.value, created.id_concept]
    } else if (props.senseId !== null) {
      await api.dictionary.linkSenseToConcept(props.senseId, created.id_concept)
      selectedConceptIds.value = [...selectedConceptIds.value, created.id_concept]
      emit("saved")
    }
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to create semantic concept."
  } finally {
    emit("operation-change", "idle")
  }
}

function handleImageUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  mediaError.value = null
  if (file.size === 0) {
    mediaError.value = "Selected image is empty."
    input.value = ""
    return
  }
  if (file.size > MAX_IMAGE_BYTES) {
    mediaError.value = "Image must be 5 MB or smaller."
    input.value = ""
    return
  }

  pendingCropFile.value = file
  cropDialogOpen.value = true
  input.value = ""
}

async function handleImageCropped(payload: { filename: string; bytes: number[] }) {
  if (props.isBusy) return
  emit("operation-change", "uploading-image")
  mediaError.value = null
  try {
    const uploaded = await api.media.uploadImage("sense", payload.filename, payload.bytes)
    imageUrl.value = uploaded.url
    imageRemoved.value = false
  } catch (err) {
    mediaError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload image."
  } finally {
    emit("operation-change", "idle")
    pendingCropFile.value = null
  }
}

function handleRemoveImage() {
  const hadSavedImage = Boolean(props.savedImageUrl?.trim())
  imageUrl.value = ""
  mediaError.value = null
  imageRemoved.value = hadSavedImage
}
</script>

<template>
  <div role="tabpanel" class="flex flex-col gap-4">
    <div class="border border-light bg-ground p-4 flex flex-col gap-3 rounded-none">
      <div class="flex items-center justify-between gap-2">
        <span class="text-sm font-bold text-main">Sense image</span>
        <button
          v-if="imageUrl"
          type="button"
          class="text-xs font-bold text-main underline bg-transparent cursor-pointer"
          :disabled="isSaving || isUploadingImage"
          @click="handleRemoveImage"
        >
          Remove Image
        </button>
      </div>
      <img
        v-if="imageUrl"
        :src="imageUrl"
        alt="Sense preview"
        class="w-full max-w-xs aspect-video border border-light object-cover rounded-none"
      />
      <p v-if="imageRemoved" class="text-xs text-dull">
        Image marked for removal — save changes to apply.
      </p>
      <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer w-fit">
        <Upload class="size-4" />
        <span>
          {{
            isUploadingImage
              ? "Uploading..."
              : imageUrl
                ? "Replace Image"
                : "Upload Image"
          }}
        </span>
        <input
          type="file"
          accept="image/*"
          class="sr-only"
          :disabled="isSaving || isUploadingImage"
          @change="handleImageUpload"
        />
      </label>
      <p v-if="mediaError" role="alert" class="text-xs font-medium text-main">
        {{ mediaError }}
      </p>
    </div>

    <section class="border border-light bg-ground p-4 flex flex-col gap-3 rounded-none">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <p class="text-sm font-bold text-main">Semantic concepts (heteronyms)</p>
          <p class="text-xs text-dull">
            Link or unlink universal concepts to connect regional equivalents.
          </p>
        </div>
        <button
          type="button"
          class="button-side button--small bg-white cursor-pointer"
          @click="showNewConceptForm = !showNewConceptForm"
        >
          {{ showNewConceptForm ? "Cancel new concept" : "+ New concept" }}
        </button>
      </div>

      <div v-if="showNewConceptForm" class="border border-light bg-white p-3 flex flex-col gap-2">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <input
            id="sense-new-concept-key"
            v-model="newConceptKey"
            type="text"
            aria-label="Concept key"
            class="field !h-10 text-sm w-full bg-white"
            placeholder="Concept key (e.g. street_market)"
            :disabled="isCreatingConcept"
          />
          <input
            id="sense-new-concept-desc"
            v-model="newConceptDesc"
            type="text"
            aria-label="Universal description"
            class="field !h-10 text-sm w-full bg-white"
            placeholder="Universal description"
            :disabled="isCreatingConcept"
          />
        </div>
        <div class="flex justify-end">
          <button
            type="button"
            class="button-main button--small cursor-pointer"
            :disabled="isCreatingConcept"
            @click="handleCreateConcept"
          >
            {{ isCreatingConcept ? "Creating..." : "Create & Link" }}
          </button>
        </div>
      </div>

      <div class="flex gap-2">
        <input
          id="sense-concept-search"
          v-model="conceptSearch"
          type="text"
          aria-label="Search concepts"
          class="field !h-10 text-sm w-full bg-white"
          placeholder="Search concepts..."
          @keyup.enter.prevent="loadConcepts(conceptSearch)"
        />
        <button
          type="button"
          class="button-side button--small bg-white inline-flex items-center gap-1.5 cursor-pointer shrink-0"
          :disabled="isLoadingConcepts"
          @click="loadConcepts(conceptSearch)"
        >
          <Search class="size-3.5" />
          <span>Search</span>
        </button>
      </div>

      <p v-if="conceptError" role="alert" class="text-xs font-medium text-main">
        {{ conceptError }}
      </p>

      <!-- Linked concepts -->
      <div class="flex flex-col gap-2">
        <p class="text-xs font-bold text-main tabular-nums">
          Linked concepts ({{ linkedConcepts.length }})
        </p>
        <div v-if="linkedConcepts.length > 0" class="flex flex-col gap-2">
          <div
            v-for="c in linkedConcepts"
            :key="c.id_concept"
            class="bg-main text-white px-3 py-2 flex items-center justify-between gap-2 rounded-none"
          >
            <div class="min-w-0 flex flex-col">
              <span class="text-xs font-bold truncate">{{ c.concept_key }}</span>
              <span v-if="c.universal_description" class="text-xs text-white/80 truncate">
                {{ c.universal_description }}
              </span>
            </div>
            <button
              type="button"
              aria-label="Unlink concept"
              class="px-2 py-0.5 text-sm font-bold bg-transparent text-white hover:opacity-75 cursor-pointer shrink-0 rounded-none"
              :disabled="isMutatingConcept"
              @click="handleToggleConcept(c.id_concept)"
            >
              ×
            </button>
          </div>
        </div>
        <p v-else class="text-xs text-dull">No concepts linked yet.</p>
      </div>

      <!-- Available concepts -->
      <div class="flex flex-col gap-2 pt-2 border-t border-light">
        <p class="text-xs font-bold text-main">Available concepts</p>
        <div v-if="availableConcepts.length > 0" class="flex flex-col gap-2 max-h-56 overflow-y-auto">
          <div
            v-for="c in availableConcepts"
            :key="c.id_concept"
            class="bg-white border border-light px-3 py-2 flex items-center justify-between gap-2 rounded-none"
          >
            <div class="min-w-0 flex flex-col">
              <span class="text-xs font-bold text-main truncate">{{ c.concept_key }}</span>
              <span v-if="c.universal_description" class="text-xs text-dull truncate">
                {{ c.universal_description }}
              </span>
            </div>
            <button
              type="button"
              class="button-side button--small cursor-pointer shrink-0"
              :disabled="isMutatingConcept"
              @click="handleToggleConcept(c.id_concept)"
            >
              + Link
            </button>
          </div>
        </div>
        <p v-else-if="!isLoadingConcepts" class="text-xs text-dull">
          No available concepts match your search.
        </p>
      </div>
    </section>

    <ImageCropDialog
      v-model:open="cropDialogOpen"
      :file="pendingCropFile"
      @cropped="handleImageCropped"
    />
  </div>
</template>
