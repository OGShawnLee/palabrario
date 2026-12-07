<script setup lang="ts">
import { onMounted, ref } from "vue"
import { Plus, Trash2, Upload } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import ImageCropDialog from "@/components/ui/ImageCropDialog.vue"
import type { SemanticConcept } from "@bindings/palabrario/pkg/models/index.js"

const MAX_IMAGE_BYTES = 5 * 1024 * 1024

defineProps<{
  mode: "new-word" | "add-sense"
  isSubmitting: boolean
  isAdmin: boolean
  submitError: string | null
}>()

const emit = defineEmits<{
  back: []
  saveDraft: []
}>()

const examples = defineModel<Array<{ sentence: string; source: string }>>("examples", {
  required: true,
})
const wordImageUrl = defineModel<string>("wordImageUrl", { required: true })
const senseImageUrl = defineModel<string>("senseImageUrl", { required: true })
const selectedConceptIds = defineModel<number[]>("selectedConceptIds", { required: true })

// Media upload states
const isUploadingWordImage = ref(false)
const isUploadingSenseImage = ref(false)
const mediaError = ref<string | null>(null)
const cropDialogOpen = ref(false)
const pendingCropFile = ref<File | null>(null)
const pendingCropCategory = ref<"word" | "sense">("sense")

// Semantic concepts (heteronyms)
const concepts = ref<SemanticConcept[]>([])
const conceptSearch = ref("")
const isLoadingConcepts = ref(false)
const showNewConceptForm = ref(false)
const newConceptKey = ref("")
const newConceptDescription = ref("")
const isCreatingConcept = ref(false)
const conceptError = ref<string | null>(null)

function addExample() {
  examples.value.push({ sentence: "", source: "" })
}

function removeExample(index: number) {
  examples.value.splice(index, 1)
}

function handleImageUpload(category: "word" | "sense", event: Event) {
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

  pendingCropCategory.value = category
  pendingCropFile.value = file
  cropDialogOpen.value = true
  input.value = ""
}

async function handleImageCropped(payload: { filename: string; bytes: number[] }) {
  const category = pendingCropCategory.value
  if (category === "word") {
    isUploadingWordImage.value = true
  } else {
    isUploadingSenseImage.value = true
  }
  mediaError.value = null

  try {
    const uploaded = await api.media.uploadImage(category, payload.filename, payload.bytes)
    if (category === "word") {
      wordImageUrl.value = uploaded.url
    } else {
      senseImageUrl.value = uploaded.url
    }
  } catch (err) {
    mediaError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload image."
  } finally {
    if (category === "word") {
      isUploadingWordImage.value = false
    } else {
      isUploadingSenseImage.value = false
    }
    pendingCropFile.value = null
  }
}

async function loadConcepts() {
  isLoadingConcepts.value = true
  conceptError.value = null
  try {
    concepts.value = await api.dictionary.listConcepts(conceptSearch.value.trim())
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to load concepts."
  } finally {
    isLoadingConcepts.value = false
  }
}

function toggleConcept(conceptId: number) {
  const idx = selectedConceptIds.value.indexOf(conceptId)
  if (idx >= 0) {
    selectedConceptIds.value.splice(idx, 1)
  } else {
    selectedConceptIds.value.push(conceptId)
  }
}

async function createConcept() {
  const key = newConceptKey.value.trim()
  const desc = newConceptDescription.value.trim()
  if (!key || !desc || isCreatingConcept.value) return

  conceptError.value = null
  isCreatingConcept.value = true
  try {
    const created = await api.dictionary.createConcept({
      concept_key: key,
      universal_description: desc,
    })
    concepts.value.unshift(created)
    if (!selectedConceptIds.value.includes(created.id_concept)) {
      selectedConceptIds.value.push(created.id_concept)
    }
    newConceptKey.value = ""
    newConceptDescription.value = ""
    showNewConceptForm.value = false
  } catch (err) {
    conceptError.value =
      err instanceof Error && err.message ? err.message : "Unable to create semantic concept."
  } finally {
    isCreatingConcept.value = false
  }
}

onMounted(() => {
  void loadConcepts()
})
</script>

<template>
  <div class="flex flex-col gap-6">
    <section class="flex flex-col gap-3">
      <div class="flex items-center justify-between gap-2">
        <div>
          <h4 class="section-label !mb-0">Contextual examples</h4>
          <p class="text-xs text-dull">Add real-world Spanish sentences (min. 5 characters).</p>
        </div>
        <button
          type="button"
          class="button-side button--small inline-flex items-center gap-1.5"
          @click="addExample"
        >
          <Plus class="size-4" />
          <span>Add example</span>
        </button>
      </div>

      <div
        v-if="examples.length === 0"
        class="border border-light bg-ground p-3 text-sm text-dull"
      >
        No examples added yet. You can still submit or add one above.
      </div>

      <div v-else class="flex flex-col gap-3">
        <div
          v-for="(example, index) in examples"
          :key="index"
          class="border border-light bg-ground p-4 flex flex-col gap-3"
        >
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-dull">Example {{ index + 1 }}</span>
            <button
              type="button"
              class="text-xs font-bold text-main underline inline-flex items-center gap-1 bg-transparent"
              @click="removeExample(index)"
            >
              <Trash2 class="size-3.5" />
              <span>Remove</span>
            </button>
          </div>
          <FormField :field-id="`example-sentence-${index}`" label="Sentence">
            <textarea
              :id="`example-sentence-${index}`"
              v-model="example.sentence"
              rows="2"
              placeholder="Por fin conseguí una chamba estable cerca de mi casa."
              class="field !h-auto min-h-20 py-3 w-full resize-none bg-white auto-grow-textarea"
            />
          </FormField>
          <FormField :field-id="`example-source-${index}`" label="Source (optional)">
            <input
              :id="`example-source-${index}`"
              v-model="example.source"
              type="text"
              placeholder="e.g. Habla cotidiana · México"
              class="field w-full bg-white"
            />
          </FormField>
        </div>
      </div>
    </section>

    <section class="flex flex-col gap-3 border-t border-light pt-5">
      <div>
        <h4 class="section-label !mb-0">Media attachments</h4>
        <p class="text-xs text-dull">Optional reference images (max 5 MB).</p>
      </div>

      <div
        v-if="mediaError"
        role="alert"
        class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
      >
        {{ mediaError }}
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div
          v-if="mode === 'new-word'"
          class="border border-light bg-ground p-4 flex flex-col gap-3"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-bold text-main">Word image</span>
            <button
              v-if="wordImageUrl"
              type="button"
              class="text-xs font-bold text-main underline bg-transparent"
              @click="wordImageUrl = ''"
            >
              Remove
            </button>
          </div>
          <img
            v-if="wordImageUrl"
            :src="wordImageUrl"
            alt="Word preview"
            class="w-full max-w-xs aspect-video border border-light object-cover"
          />
          <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer w-fit">
            <Upload class="size-4" />
            <span>{{ isUploadingWordImage ? "Uploading..." : "Upload word image" }}</span>
            <input
              type="file"
              accept="image/*"
              class="sr-only"
              :disabled="isUploadingWordImage"
              @change="handleImageUpload('word', $event)"
            />
          </label>
        </div>

        <div class="border border-light bg-ground p-4 flex flex-col gap-3">
          <div class="flex items-center justify-between gap-2">
            <span class="text-sm font-bold text-main">Sense image</span>
            <button
              v-if="senseImageUrl"
              type="button"
              class="text-xs font-bold text-main underline bg-transparent"
              @click="senseImageUrl = ''"
            >
              Remove
            </button>
          </div>
          <img
            v-if="senseImageUrl"
            :src="senseImageUrl"
            alt="Sense preview"
            class="w-full max-w-xs aspect-video border border-light object-cover"
          />
          <label class="button-side button--small inline-flex items-center gap-2 cursor-pointer w-fit">
            <Upload class="size-4" />
            <span>{{ isUploadingSenseImage ? "Uploading..." : "Upload sense image" }}</span>
            <input
              type="file"
              accept="image/*"
              class="sr-only"
              :disabled="isUploadingSenseImage"
              @change="handleImageUpload('sense', $event)"
            />
          </label>
        </div>
      </div>
    </section>

    <section class="flex flex-col gap-3 border-t border-light pt-5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h4 class="section-label !mb-0">Heteronym concepts</h4>
          <p class="text-xs text-dull">
            Link this sense to a universal semantic concept to connect regional equivalents.
          </p>
        </div>
        <button
          type="button"
          class="button-side button--small"
          @click="showNewConceptForm = !showNewConceptForm"
        >
          {{ showNewConceptForm ? "Cancel new concept" : "+ New concept" }}
        </button>
      </div>

      <div
        v-if="conceptError"
        role="alert"
        class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
      >
        {{ conceptError }}
      </div>

      <div
        v-if="showNewConceptForm"
        class="border border-light bg-ground p-4 flex flex-col gap-3"
      >
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <FormField field-id="new-concept-key" label="Concept key">
            <input
              id="new-concept-key"
              v-model="newConceptKey"
              type="text"
              aria-label="Concept key"
              placeholder="e.g. street_market"
              class="field w-full bg-white"
            />
          </FormField>
          <FormField field-id="new-concept-desc" label="Universal description">
            <input
              id="new-concept-desc"
              v-model="newConceptDescription"
              type="text"
              aria-label="Universal description"
              placeholder="e.g. Mercado ambulante tradicional al aire libre"
              class="field w-full bg-white"
            />
          </FormField>
        </div>
        <button
          type="button"
          class="button-main button--small w-fit"
          :disabled="!newConceptKey.trim() || !newConceptDescription.trim() || isCreatingConcept"
          @click="createConcept"
        >
          {{ isCreatingConcept ? "Creating..." : "Create & Link Concept" }}
        </button>
      </div>

      <div class="flex gap-2">
        <input
          id="proposal-concept-search"
          v-model="conceptSearch"
          type="text"
          aria-label="Filter semantic concepts"
          placeholder="Filter semantic concepts..."
          class="field flex-1"
          @keydown.enter.prevent="loadConcepts"
        />
        <button
          type="button"
          class="button-side"
          :disabled="isLoadingConcepts"
          @click="loadConcepts"
        >
          Filter
        </button>
      </div>

      <div v-if="concepts.length > 0" class="flex flex-wrap gap-2">
        <button
          v-for="concept in concepts"
          :key="concept.id_concept"
          type="button"
          class="button--small text-left"
          :class="selectedConceptIds.includes(concept.id_concept) ? 'button-main' : 'button-side'"
          :aria-pressed="selectedConceptIds.includes(concept.id_concept)"
          @click="toggleConcept(concept.id_concept)"
        >
          {{ concept.concept_key }} · {{ concept.universal_description }}
        </button>
      </div>
      <p v-else class="text-xs text-dull">No semantic concepts found.</p>
    </section>

    <div
      v-if="submitError"
      role="alert"
      class="border border-main bg-white px-4 py-3 text-sm font-medium text-main"
    >
      {{ submitError }}
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3 pt-4 border-t border-light">
      <button
        type="button"
        class="button-side"
        :disabled="isSubmitting"
        @click="emit('back')"
      >
        Back
      </button>
      <div class="flex flex-wrap items-center gap-3">
        <button
          type="button"
          class="button-side"
          :disabled="isSubmitting"
          @click="emit('saveDraft')"
        >
          Save as Draft
        </button>
        <button
          type="submit"
          class="button-main"
          :disabled="isSubmitting"
        >
          {{
            isSubmitting
              ? "Submitting..."
              : isAdmin
                ? "Publish Entry"
                : "Submit Proposal"
          }}
        </button>
      </div>
    </div>

    <ImageCropDialog
      v-model:open="cropDialogOpen"
      :file="pendingCropFile"
      @cropped="handleImageCropped"
    />
  </div>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
