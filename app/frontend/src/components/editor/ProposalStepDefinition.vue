<script setup lang="ts">
import FormField from "@/components/FormField.vue"

const CEFR_OPTIONS = [
  { value: "A1", label: "A1" },
  { value: "A2", label: "A2" },
  { value: "B1", label: "B1" },
  { value: "B2", label: "B2" },
  { value: "C1", label: "C1" },
  { value: "C2", label: "C2" },
  { value: "NATIVO", label: "Native" },
]

const FREQUENCY_OPTIONS = [
  { value: "EVERYDAY", label: "Everyday" },
  { value: "COMMON", label: "Common" },
  { value: "RARE", label: "Rare" },
  { value: "SLANG", label: "Slang" },
  { value: "ARCHAIC", label: "Archaic" },
]

defineProps<{
  isStep2Valid: boolean
}>()

const emit = defineEmits<{
  back: []
  next: []
}>()

const shortDefinition = defineModel<string>("shortDefinition", { required: true })
const definition = defineModel<string>("definition", { required: true })
const cefrLevel = defineModel<string>("cefrLevel", { required: true })
const usageFrequency = defineModel<string>("usageFrequency", { required: true })
const isPrimary = defineModel<boolean>("isPrimary", { required: true })
const isTabooOrVulgar = defineModel<boolean>("isTabooOrVulgar", { required: true })
const culturalNote = defineModel<string>("culturalNote", { required: true })
</script>

<template>
  <div class="flex flex-col gap-6">
    <FormField
      field-id="sense-short-definition"
      label="Short definition"
      hint="Concise gloss (up to 255 characters) for search results and trivia."
    >
      <input
        id="sense-short-definition"
        v-model="shortDefinition"
        type="text"
        required
        maxlength="255"
        aria-label="Short definition"
        placeholder="e.g. Trabajo, empleo u ocupación"
        class="field w-full"
      />
    </FormField>

    <FormField field-id="sense-definition" label="Full lexicographical definition">
      <textarea
        id="sense-definition"
        v-model="definition"
        rows="3"
        required
        aria-label="Full lexicographical definition"
        placeholder="Formal, clear definition in Spanish..."
        class="field !h-auto min-h-24 py-3 w-full resize-none auto-grow-textarea"
      />
    </FormField>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div class="flex flex-col gap-2">
        <p class="section-label !mb-0">CEFR level</p>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="level in CEFR_OPTIONS"
            :key="level.value"
            type="button"
            class="button--small"
            :class="cefrLevel === level.value ? 'button-main' : 'button-side'"
            :aria-pressed="cefrLevel === level.value"
            @click="cefrLevel = level.value"
          >
            {{ level.label }}
          </button>
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <p class="section-label !mb-0">Usage frequency</p>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="freq in FREQUENCY_OPTIONS"
            :key="freq.value"
            type="button"
            class="button--small"
            :class="usageFrequency === freq.value ? 'button-main' : 'button-side'"
            :aria-pressed="usageFrequency === freq.value"
            @click="usageFrequency = freq.value"
          >
            {{ freq.label }}
          </button>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 border border-light bg-ground p-4">
      <label class="flex items-center gap-3 text-sm font-medium text-main cursor-pointer">
        <input v-model="isPrimary" type="checkbox" class="size-4 accent-black" />
        <span>Primary sense for this word</span>
      </label>
      <label class="flex items-center gap-3 text-sm font-medium text-main cursor-pointer">
        <input
          v-model="isTabooOrVulgar"
          type="checkbox"
          class="size-4 accent-black"
        />
        <span>Taboo or vulgar register</span>
      </label>
    </div>

    <FormField
      field-id="sense-cultural-note"
      label="Cultural note (optional)"
      hint="Pragmatic nuance or false-friend warning across regions."
    >
      <textarea
        id="sense-cultural-note"
        v-model="culturalNote"
        rows="2"
        aria-label="Cultural note (optional)"
        placeholder="Usage notes across regions..."
        class="field !h-auto min-h-20 py-3 w-full resize-none auto-grow-textarea"
      />
    </FormField>

    <div class="flex items-center justify-between pt-2 border-t border-light">
      <button type="button" class="button-side" @click="emit('back')">Back</button>
      <button
        type="button"
        class="button-main"
        :disabled="!isStep2Valid"
        @click="emit('next')"
      >
        Continue to Examples &amp; Media
      </button>
    </div>
  </div>
</template>

<style scoped>
.auto-grow-textarea {
  field-sizing: content;
}
</style>
