import { watch } from "vue"
import { createRouter, createWebHashHistory } from "vue-router"
import { AccountRole } from "@bindings/palabrario/pkg/models/index.js"
import { useAuth } from "@/composables/useAuth"
import AppLayout from "@/layouts/AppLayout.vue"
import AuthLayout from "@/layouts/AuthLayout.vue"
import HomeView from "@/views/HomeView.vue"

declare module "vue-router" {
  interface RouteMeta {
    requiresAuth?: boolean
    guestOnly?: boolean
    allowedRoles?: AccountRole[]
  }
}

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: "/",
      component: AppLayout,
      children: [
        { path: "", name: "home", component: HomeView },
        { path: "dictionary", name: "dictionary", component: () => import("@/views/DictionaryView.vue") },
        {
          path: "dictionary/word/:id",
          name: "word-detail",
          component: () => import("@/views/WordDetailView.vue"),
          meta: {
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Dictionary", to: "/dictionary" },
              { label: "Word Detail" },
            ],
          },
        },
        {
          path: "collections",
          name: "collections",
          component: () => import("@/views/CollectionsView.vue"),
          meta: { breadcrumb: [{ label: "Home", to: "/" }, { label: "Collections" }] },
        },
        {
          path: "collections/:id",
          name: "collection-detail",
          component: () => import("@/views/CollectionDetailView.vue"),
          meta: {
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Collections", to: "/collections" },
              { label: "Collection Detail" },
            ],
          },
        },
        {
          path: "decks",
          name: "decks",
          component: () => import("@/views/DecksView.vue"),
          meta: { breadcrumb: [{ label: "Home", to: "/" }, { label: "Decks" }] },
        },
        {
          path: "decks/:id",
          name: "deck-detail",
          component: () => import("@/views/DeckDetailView.vue"),
          meta: {
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Decks", to: "/decks" },
              { label: "Deck Detail" },
            ],
          },
        },
        {
          path: "arena",
          name: "arena",
          component: () => import("@/views/ArenaView.vue"),
          meta: { breadcrumb: [{ label: "Home", to: "/" }, { label: "Arena" }] },
        },
        {
          path: "arena/room/:roomCode",
          name: "arena-room",
          component: () => import("@/views/ArenaRoomView.vue"),
          meta: {
            requiresAuth: true,
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Arena", to: "/arena" },
              { label: "Room" },
            ],
          },
        },
        {
          path: "arena/history",
          name: "arena-history",
          component: () => import("@/views/ArenaHistoryView.vue"),
          meta: {
            requiresAuth: true,
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Arena", to: "/arena" },
              { label: "Match History" },
            ],
          },
        },
        {
          path: "u/:username",
          name: "profile",
          component: () => import("@/views/ProfileView.vue"),
          meta: {
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Profile" },
              { label: "User" },
            ],
          },
        },
        {
          path: "studio",
          name: "studio",
          component: () => import("@/views/StudioView.vue"),
          meta: {
            requiresAuth: true,
            breadcrumb: [{ label: "Home", to: "/" }, { label: "Studio" }],
          },
        },
        {
          path: "studio/decks/:id",
          name: "studio-deck-detail",
          component: () => import("@/views/studio/StudioDeckDetailView.vue"),
          meta: {
            requiresAuth: true,
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Studio", to: "/studio" },
              { label: "Deck" },
            ],
          },
        },
        {
          path: "studio/collections/:id",
          name: "studio-collection-detail",
          component: () => import("@/views/studio/StudioCollectionDetailView.vue"),
          meta: {
            requiresAuth: true,
            breadcrumb: [
              { label: "Home", to: "/" },
              { label: "Studio", to: "/studio" },
              { label: "Collection" },
            ],
          },
        },
        {
          path: "editor",
          name: "editor",
          component: () => import("@/views/EditorView.vue"),
          meta: {
            requiresAuth: true,
            allowedRoles: [AccountRole.RoleEditor, AccountRole.RoleAdmin],
            breadcrumb: [{ label: "Home", to: "/" }, { label: "Editor" }],
          },
        },
        {
          path: "admin",
          name: "admin",
          component: () => import("@/views/AdminView.vue"),
          meta: {
            requiresAuth: true,
            allowedRoles: [AccountRole.RoleAdmin],
            breadcrumb: [{ label: "Home", to: "/" }, { label: "Admin" }],
          },
        },
        {
          path: "settings",
          name: "settings",
          component: () => import("@/views/SettingsView.vue"),
          meta: {
            requiresAuth: true,
            breadcrumb: [{ label: "Home", to: "/" }, { label: "Settings" }],
          },
        },
      ],
    },
    {
      path: "/auth",
      component: AuthLayout,
      children: [
        {
          path: "sign-in",
          name: "sign-in",
          component: () => import("@/views/auth/SignInView.vue"),
          meta: { guestOnly: true },
        },
        {
          path: "sign-up",
          name: "sign-up",
          component: () => import("@/views/auth/SignUpView.vue"),
          meta: { guestOnly: true },
        },
      ],
    },
  ],
})

const { currentUser, isAuthenticated, sessionNotice, init } = useAuth()

router.beforeEach(async (to) => {
  await init()
  if (to.meta.requiresAuth && !isAuthenticated.value) {
    return { name: "sign-in", query: { redirect: to.fullPath } }
  }
  if (to.meta.guestOnly && isAuthenticated.value) {
    return { name: "dictionary" }
  }
  if (
    to.meta.allowedRoles?.length &&
    (!currentUser.value || !to.meta.allowedRoles.includes(currentUser.value.role))
  ) {
    return { name: "dictionary" }
  }
})

watch(currentUser, (user) => {
  if (!user && sessionNotice.value && router.currentRoute.value.meta.requiresAuth) {
    void router.replace({
      name: "sign-in",
      query: { redirect: router.currentRoute.value.fullPath },
    })
  }
})

export default router
