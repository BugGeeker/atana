import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('../pages/LoginPage.vue'),
      meta: { public: true, blank: true, title: '登录' },
    },
    { path: '/', redirect: '/dashboard' },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: () => import('../pages/DashboardPage.vue'),
      meta: { title: '概览' },
    },
    {
      path: '/favorites',
      name: 'favorites',
      component: () => import('../pages/FavoritesPage.vue'),
      meta: { title: '收藏' },
    },
    {
      path: '/library',
      name: 'library',
      component: () => import('../pages/LibraryPage.vue'),
      meta: { title: '媒体库内容' },
    },
    {
      path: '/movies',
      name: 'movies',
      component: () => import('../pages/MoviesPage.vue'),
      meta: { title: '影片库' },
    },
    {
      path: '/play/:id(\\d+)',
      name: 'player',
      component: () => import('../pages/PlayerPage.vue'),
      meta: { blank: true, title: '正在播放' },
    },
    {
      path: '/movies/:id(\\d+)',
      name: 'movie-detail',
      component: () => import('../pages/MovieDetailPage.vue'),
      meta: { title: '影片详情' },
    },
    {
      path: '/series',
      name: 'series',
      component: () => import('../pages/SeriesPage.vue'),
      meta: { title: '剧集' },
    },
    {
      path: '/series/:id(\\d+)',
      name: 'series-detail',
      component: () => import('../pages/SeriesDetailPage.vue'),
      meta: { title: '剧集详情' },
    },
    {
      path: '/episodes/:id(\\d+)',
      name: 'episode-detail',
      component: () => import('../pages/EpisodeDetailPage.vue'),
      meta: { title: '单集详情' },
    },
    {
      path: '/collections',
      name: 'collections',
      component: () => import('../pages/CollectionsPage.vue'),
      meta: { title: '合集' },
    },
    {
      path: '/collections/:id(\\d+)',
      name: 'collection-detail',
      component: () => import('../pages/CollectionDetailPage.vue'),
      meta: { title: '合集详情' },
    },
    {
      path: '/actors',
      name: 'actors',
      component: () => import('../pages/ActorsPage.vue'),
      meta: { title: '演员' },
    },
    {
      path: '/actors/:id(\\d+)',
      name: 'actor-detail',
      component: () => import('../pages/ActorDetailPage.vue'),
      meta: { title: '演职人员详情' },
    },
    {
      path: '/categories',
      name: 'categories',
      component: () => import('../pages/CategoriesPage.vue'),
      meta: { title: '分类' },
    },
    {
      path: '/libraries',
      name: 'libraries',
      component: () => import('../pages/LibrariesPage.vue'),
      meta: { title: '媒体库' },
    },
    {
      path: '/storages',
      name: 'storages',
      component: () => import('../pages/StoragesPage.vue'),
      meta: { title: '存储位置', admin: true },
    },
    {
      path: '/scrape-sources',
      name: 'scrape-sources',
      component: () => import('../pages/ScrapeSourcesPage.vue'),
      meta: { title: '刮削源', admin: true },
    },
    {
      path: '/subtitle-sources',
      name: 'subtitle-sources',
      component: () => import('../pages/SubtitleSourcesPage.vue'),
      meta: { title: '字幕源', admin: true },
    },
    {
      path: '/translate',
      name: 'translate',
      component: () => import('../pages/TranslateProvidersPage.vue'),
      meta: { title: '翻译服务', admin: true },
    },
    {
      path: '/users',
      name: 'users',
      component: () => import('../pages/UsersPage.vue'),
      meta: { title: '用户管理', admin: true },
    },
    { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  document.title = to.meta.title ? `${String(to.meta.title)} · Atana` : 'Atana 影片管理系统'

  if (to.meta.public) {
    if (auth.token && auth.user) return '/dashboard'
    return true
  }
  if (!auth.token) {
    return {
      path: '/login',
      query: to.fullPath && to.fullPath !== '/' ? { redirect: to.fullPath } : {},
    }
  }
  if (!auth.user) {
    try {
      await auth.fetchMe()
    } catch {
      auth.logout()
      return { path: '/login' }
    }
  }
  if (to.meta.admin && !auth.isAdmin) return '/dashboard'
  return true
})

export default router
