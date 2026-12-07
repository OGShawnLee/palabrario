<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Upload } from "lucide-vue-next"
import { api } from "@/api"
import FormField from "@/components/FormField.vue"
import AppDialog from "@/components/ui/AppDialog.vue"
import ImageCropDialog from "@/components/ui/ImageCropDialog.vue"
import {
  type Region,
  type UpdateWordRequest,
  type WordDetail,
  WordGender,
} from "@bindings/palabrario/pkg/models/index.js"

const BASE_POS_OPTIONS = [
  "sustantivo",
  "verbo",
  "adjetivo",
  "adverbio",
  "modismo",
  "interjección",
  "expresión",
]

const GENDER_OPTIONS: Array<{ value: WordGender; label: string }> = [
  { value: WordGender.GenderMale, label: "Male" },
  { value: WordGender.GenderFemale, label: "Female" },
  { value: WordGender.GenderNeutral, label: "Neutral" },
  { value: WordGender.GenderAmbiguous, label: "Ambiguous" },
]

const open = defineModel<boolean>("open", { default: false })

const props = defineProps<{
  word: WordDetail
}>()

const emit = defineEmits<{
  saved: [word: WordDetail]
}>()

const lemma = ref("")
const partOfSpeech = ref("sustantivo")
const gender = ref<WordGender>(WordGender.GenderNeutral)
const originRegionCode = ref("")
const etymology = ref("")
const friendlyBlurb = ref("")
const imageUrl = ref("")
const imageRemoved = ref(false)
const isUploadingImage = ref(false)
const mediaError = ref<string | null>(null)
const cropDialogOpen = ref(false)
const pendingCropFile = ref<File | null>(null)
const MAX_IMAGE_BYTES = 5 * 1024 * 1024

const regions = ref<Region[]>([])
const isLoadingRegions = ref(false)
const isSaving = ref(false)
const submitError = ref<string | null>(null)

const posOptions = computed(() => {
  const current = props.word.part_of_speech?.trim()
  if (current && !BASE_POS_OPTIONS.includes(current)) {
    return [current, ...BASE_POS_OPTIONS]
  }
  return BASE_POS_OPTIONS
})

function syncFormFromWord() {
  lemma.value = props.word.lemma ?? ""
  partOfSpeech.value = props.word.part_of_speech || "sustantivo"
  gender.value = props.word.gender || WordGender.GenderNeutral
  originRegionCode.value = props.word.origin_region?.code ?? ""
  etymology.value = props.word.etymology ?? ""
  friendlyBlurb.value = props.word.friendly_blurb ?? ""
  imageUrl.value = props.word.image_url ?? ""
  imageRemoved.value = false
  mediaError.value = null
  submitError.value = null
}

function handleRemoveImage() {
  const hadSavedImage = Boolean(props.word.image_url?.trim())
  imageUrl.value = ""
  mediaError.value = null
  imageRemoved.value = hadSavedImage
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
  isUploadingImage.value = true
  mediaError.value = null
  try {
    const uploaded = await api.media.uploadImage("word", payload.filename, payload.bytes)
    imageUrl.value = uploaded.url
    imageRemoved.value = false
  } catch (err) {
    mediaError.value =
      err instanceof Error && err.message ? err.message : "Unable to upload image."
  } finally {
    isUploadingImage.value = false
    pendingCropFile.value = null
  }
}

async function ensureRegionsLoaded() {
  if (regions.value.length > 0 || isLoadingRegions.value) return
  isLoadingRegions.value = true
  try {
    regions.value = (await api.dictionary.listRegions()) ?? []
  } catch {
    // Non-fatal: keep existing region value selectable
  } finally {
    isLoadingRegions.value = false
  }
}

watch(
  () => open.value,
  (isOpen) => {
    if (isOpen) {
      syncFormFromWord()
      void ensureRegionsLoaded()
    }
  },
  { immediate: true },
)

async function handleSubmit() {
  if (isSaving.value) return
  const trimmedLemma = lemma.value.trim()
  const trimmedPos = partOfSpeech.value.trim()
  if (!trimmedLemma) {
    submitError.value = "Lemma is required."
    return
  }
  if (!trimmedPos) {
    submitError.value = "Part of speech is required."
    return
  }

  isSaving.value = true
  submitError.value = null
  try {
    const trimmedEtymology = etymology.value.trim()
    const trimmedBlurb = friendlyBlurb.value.trim()
    const payload: UpdateWordRequest = {
      lemma: trimmedLemma,
      part_of_speech: trimmedPos,
      gender: gender.value,
      origin_region_code: originRegionCode.value.trim() || null,
      etymology: trimmedEtymology || null,
      friendly_blurb: trimmedBlurb || null,
      image_url: imageUrl.value.trim() || null,
    }
    const updated = await api.dictionary.updateWord(props.word.id_word, payload)
    emit("saved", updated)
    open.value = false
  } catch (err) {
    submitError.value =
      err instanceof Error && err.message
        ? err.message
        : "Unable to save word changes."
  } finally {
    isSaving.value = false
  }
}
</script>

<template>
  <AppDialog
    v-model:open="open"
    title="Edit Word"
    description="Update the canonical lemma, grammatical metadata, origin region, and editorial overview."
    size="md"
  >
    <form class="flex flex-col gap-4" novalidate @submit.prevent="handleSubmit">
      <FormField field-id="edit-word-lemma" label="Lemma">
        <input
          id="edit-word-lemma"
          v-model="lemma"
          type="text"
          required
          aria-label="Lemma"
          class="field w-full bg-white"
          :disabled="isSaving"
        />
      </FormField>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <FormField field-id="edit-word-pos" label="Part of speech">
          <select
            id="edit-word-pos"
            v-model="partOfSpeech"
            aria-label="Part of speech"
            class="field w-full bg-white"
            :disabled="isSaving"
          >
            <option v-for="pos in posOptions" :key="pos" :value="pos">
              {{ pos }}
            </option>
          </select>
        </FormField>

        <FormField field-id="edit-word-gender" label="Grammatical gender">
          <select
            id="edit-word-gender"
            v-model="gender"
            aria-label="Grammatical gender"
            class="field w-full bg-white"
            :disabled="isSaving"
          >
            <option v-for="opt in GENDER_OPTIONS" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>
        </FormField>
      </div>

      <FormField field-id="edit-word-origin" label="Origin region">
        <select
          id="edit-word-origin"
          v-model="originRegionCode"
          aria-label="Origin region"
          class="field w-full bg-white"
          :disabled="isSaving || isLoadingRegions"
        >
          <option value="">None / Pan-Hispanic</option>
          <option v-for="region in regions" :key="region.code" :value="region.code">
            {{ region.name }}
          </option>
        </select>
      </FormField>

      <FormField field-id="edit-word-etymology" label="Etymology">
        <textarea
          id="edit-word-etymology"
          v-model="etymology"
          rows="2"
          aria-label="Etymology"
          class="field !h-auto min-h-20 py-3 w-full bg-white resize-none auto-grow-textarea"
          placeholder="Optional historical or linguistic origin..."
          :disabled="isSaving"
        />
      </FormField>

      <FormField field-id="edit-word-blurb" label="Editorial overview">
        <textarea
          id="edit-word-blurb"
          v-model="friendlyBlurb"
          rows="3"
          aria-label="Editorial overview"
          class="field !h-auto min-h-24 py-3 w-full bg-white resize-none auto-grow-textarea"
          placeholder="Concise editorial introduction for learners..."
          :disabled="isSaving"
        />
      </FormField>

      <div class="border border-light bg-ground p-4 flex flex-col gap-3 rounded-none">
        <div class="flex items-center justify-between gap-2">
          <span class="text-sm font-bold text-main">Word image</span>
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
          alt="Word preview"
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
        <p
          v-if="mediaError"
          role="alert"
          class="text-xs font-medium text-main"
        >
          {{ mediaError }}
        </p>
      </div>

      <div
        v-if="submitError"
        role="alert"
        class="border border-main bg-ground px-4 py-3 text-sm font-medium text-main rounded-none"
      >
        {{ submitError }}
      </div>

      <div class="flex items-center justify-end gap-3 pt-2 border-t border-light">
        <button
          type="button"
          class="button-side button--small cursor-pointer"
          :disabled="isSaving"
          @click="open = false"
        >
          Cancel
        </button>
        <button
          type="submit"
          class="button-main button--small cursor-pointer"
          :disabled="isSaving"
        >
          {{ isSaving ? "Saving..." : "Save Changes" }}
        </button>
      </div>
    </form>
  </AppDialog>

  <ImageCropDialog
    v-model:open="cropDialogOpen"
    :file="pendingCropFile"
    @cropped="handleImageCropped"
  />
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
