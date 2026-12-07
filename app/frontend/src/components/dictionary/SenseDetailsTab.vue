<script setup lang="ts">
import FormField from "@/components/FormField.vue"
import type { Region } from "@bindings/palabrario/pkg/models/index.js"

const CEFR_OPTIONS = ["A1", "A2", "B1", "B2", "C1", "C2", "NATIVO"] as const

const FREQUENCY_OPTIONS: Array<{ value: string; label: string }> = [
  { value: "EVERYDAY", label: "Everyday" },
  { value: "COMMON", label: "Common" },
  { value: "SLANG", label: "Slang" },
  { value: "RARE", label: "Rare" },
  { value: "ARCHAIC", label: "Archaic" },
]

defineProps<{
  regions: Region[]
  isLoadingRegions: boolean
  isSaving: boolean
}>()

const regionCode = defineModel<string>("regionCode", { required: true })
const cefrLevel = defineModel<string>("cefrLevel", { required: true })
const usageFrequency = defineModel<string>("usageFrequency", { required: true })
const shortDefinition = defineModel<string>("shortDefinition", { required: true })
const definition = defineModel<string>("definition", { required: true })
const culturalNote = defineModel<string>("culturalNote", { required: true })
const isPrimary = defineModel<boolean>("isPrimary", { required: true })
const isTabooOrVulgar = defineModel<boolean>("isTabooOrVulgar", { required: true })
</script>

<template>
  <div role="tabpanel" class="flex flex-col gap-4">
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <FormField field-id="sense-region" label="Region">
        <select
          id="sense-region"
          v-model="regionCode"
          aria-label="Region"
          class="field w-full bg-white"
          :disabled="isSaving || isLoadingRegions"
        >
          <option value="" disabled>Select region</option>
          <option v-for="region in regions" :key="region.code" :value="region.code">
            {{ region.name }}
          </option>
        </select>
      </FormField>

      <FormField field-id="sense-cefr" label="CEFR level">
        <select
          id="sense-cefr"
          v-model="cefrLevel"
          aria-label="CEFR level"
          class="field w-full bg-white"
          :disabled="isSaving"
        >
          <option v-for="level in CEFR_OPTIONS" :key="level" :value="level">
            {{ level }}
          </option>
        </select>
      </FormField>

      <FormField field-id="sense-frequency" label="Usage frequency">
        <select
          id="sense-frequency"
          v-model="usageFrequency"
          aria-label="Usage frequency"
          class="field w-full bg-white"
          :disabled="isSaving"
        >
          <option v-for="freq in FREQUENCY_OPTIONS" :key="freq.value" :value="freq.value">
            {{ freq.label }}
          </option>
        </select>
      </FormField>
    </div>

    <FormField field-id="sense-short-def" label="Short definition">
      <input
        id="sense-short-def"
        v-model="shortDefinition"
        type="text"
        maxlength="255"
        required
        aria-label="Short definition"
        class="field w-full bg-white"
        placeholder="Concise gloss (max 255 characters)..."
        :disabled="isSaving"
      />
    </FormField>

    <FormField field-id="sense-definition" label="Full definition">
      <textarea
        id="sense-definition"
        v-model="definition"
        rows="3"
        required
        aria-label="Full definition"
        class="field !h-auto min-h-24 py-3 w-full bg-white resize-none auto-grow-textarea"
        placeholder="Detailed semantic explanation..."
        :disabled="isSaving"
      />
    </FormField>

    <FormField field-id="sense-cultural-note" label="Cultural note (optional)">
      <textarea
        id="sense-cultural-note"
        v-model="culturalNote"
        rows="2"
        aria-label="Cultural note (optional)"
        class="field !h-auto min-h-20 py-3 w-full bg-white resize-none auto-grow-textarea"
        placeholder="Register, pragmatics, or cultural context..."
        :disabled="isSaving"
      />
    </FormField>

    <div class="flex flex-wrap items-center gap-6 pt-1">
      <label class="inline-flex items-center gap-2 text-sm text-main cursor-pointer">
        <input
          v-model="isPrimary"
          type="checkbox"
          class="size-4 accent-black rounded-none"
          :disabled="isSaving"
        />
        <span>Primary sense</span>
      </label>

      <label class="inline-flex items-center gap-2 text-sm text-main cursor-pointer">
        <input
          v-model="isTabooOrVulgar"
          type="checkbox"
          class="size-4 accent-black rounded-none"
          :disabled="isSaving"
        />
        <span>Taboo or vulgar register</span>
      </label>
    </div>
  </div>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
