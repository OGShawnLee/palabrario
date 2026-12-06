<script setup lang="ts">
import { computed, onUnmounted, watch } from "vue"
import { RouterLink, useRoute } from "vue-router"
import { api } from "@/api"
import WordOfTheDayCard from "@/components/dictionary/WordOfTheDayCard.vue"
import { breadcrumbLeafLabel } from "@/components/ui/AppBreadcrumb.vue"
import { useAsyncResource } from "@/composables/useAsyncResource"
import { useAuth } from "@/composables/useAuth"
import { AccountRole, type WordDetail } from "@bindings/palabrario/pkg/models/index.js"

const route = useRoute()
const { currentUser } = useAuth()

const canEditWord = computed(
  () =>
    currentUser.value?.role === AccountRole.RoleEditor ||
    currentUser.value?.role === AccountRole.RoleAdmin,
)

const canEditSenses = computed(
  () => currentUser.value?.role === AccountRole.RoleAdmin,
)

const {
  data: word,
  isInitialLoading: isLoading,
  load: loadResource,
  reset: resetWord,
} = useAsyncResource<WordDetail>()

async function load() {
  const id = Number(route.params.id)
  if (!Number.isInteger(id) || id <= 0) {
    resetWord()
    breadcrumbLeafLabel.value = null
    return
  }

  const preserveData = word.value?.id_word === id
  await loadResource(() => api.dictionary.getWordById(id), { preserveData })
  breadcrumbLeafLabel.value = word.value?.lemma ?? null
}

watch(() => route.params.id, load, { immediate: true })
onUnmounted(() => {
  breadcrumbLeafLabel.value = null
})
</script>

<template>
  <main class="flex-1 w-full max-w-6xl mx-auto px-4 pt-6 pb-20">
    <div v-if="isLoading" class="border border-light bg-ground p-6 text-sm text-dull">
      Loading dictionary entry...
    </div>
    <div v-else-if="!word" class="border border-light bg-ground p-8 text-center">
      <p class="text-sm text-dull mb-4">Word not found.</p>
      <RouterLink
        to="/dictionary"
        class="text-sm font-semibold text-main inline-flex items-center gap-1 hover:underline"
      >
        ← Back to Dictionary
      </RouterLink>
    </div>
    <WordOfTheDayCard
      v-else
      :word="word"
      :can-edit-word="canEditWord"
      :can-edit-senses="canEditSenses"
      eyebrow="Dictionary Entry"
      heading-tag="h1"
      footer-link="dictionary"
      @updated="load"
    />
  </main>
</template>
