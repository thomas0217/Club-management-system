import { createRouter, createWebHistory } from 'vue-router';
import Login from '../views/Login.vue';
import MainLayout from '../layouts/MainLayout.vue';
import { useAuthStore } from '../stores/auth';

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: Login,
      meta: { guest: true }
    },
    {
      path: '/',
      component: MainLayout,
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'home',
          component: () => import('../views/Home.vue'),
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('../views/UserManagement.vue'),
          meta: { requiresAdmin: true }
        },
        {
          path: 'events',
          name: 'events',
          component: () => import('../views/EventManagement.vue'),
        },
        {
          path: 'reimbursements',
          name: 'reimbursements',
          component: () => import('../views/ReimbursementManagement.vue'),
        },
        {
          path: 'reimbursements/approvals',
          name: 'reimbursement-approvals',
          component: () => import('../views/ReimbursementApprovals.vue'),
        },
        {
          path: 'reimbursements/archive',
          name: 'reimbursement-archive',
          component: () => import('../views/ReimbursementArchive.vue'),
          meta: { requiresAdmin: true }
        },

        {
          path: 'transactions',
          name: 'transactions',
          component: () => import('../views/TransactionManagement.vue'),
          meta: { requiresSuperuser: true }
        }
      ]
    }
  ]
});

router.beforeEach(async (to, _from, next) => {
  const authStore = useAuthStore();

  // Wait for user to be fetched if token exists but user is null
  if (authStore.token && !authStore.user) {
    await authStore.fetchUser();
  }

  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next('/login');
  } else if (to.meta.guest && authStore.isAuthenticated) {
    next('/');
  } else if (to.meta.requiresAdmin && !authStore.isAdmin) {
    next('/');
  } else if (to.meta.requiresSuperuser && !authStore.canManageTransactions) {
    next('/');
  } else {
    next();
  }
});

export default router;
