<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Page Header -->
      <div>
        <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
          {{ t('plans.title') }}
        </h1>
        <p class="mt-2 text-sm text-gray-500 dark:text-dark-400">
          {{ t('plans.description') }}
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div
          class="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"
        ></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="plans.length === 0" class="card p-12 text-center">
        <div
          class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 dark:bg-dark-700"
        >
          <Icon name="creditCard" size="xl" class="text-gray-400" />
        </div>
        <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('plans.noPlans') }}
        </h3>
        <p class="text-gray-500 dark:text-dark-400">
          {{ t('plans.noPlansDesc') }}
        </p>
      </div>

      <!-- Plans Grid -->
      <div v-else class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="plan in plans"
          :key="plan.id"
          class="card overflow-hidden transition-shadow hover:shadow-lg"
        >
          <!-- Plan Header -->
          <div
            class="bg-gradient-to-br from-primary-500 to-primary-600 px-6 py-8 text-center text-white"
          >
            <h3 class="text-xl font-bold">{{ plan.name }}</h3>
            <p v-if="plan.description" class="mt-2 text-sm text-primary-100">
              {{ plan.description }}
            </p>
          </div>

          <!-- Plan Details -->
          <div class="p-6">
            <!-- Price -->
            <div class="mb-6 text-center">
              <div class="text-3xl font-bold text-gray-900 dark:text-white">
                ¥{{ plan.price_cny.toFixed(2) }}
              </div>
              <div class="mt-1 text-sm text-gray-500 dark:text-dark-400">
                ${{ plan.price_usd.toFixed(2) }} USD
              </div>
            </div>

            <!-- Validity -->
            <div class="mb-6 space-y-2 border-b border-gray-200 pb-4 dark:border-dark-700">
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-500 dark:text-dark-400">{{ t('plans.validity') }}</span>
                <span class="font-medium text-gray-900 dark:text-white">
                  {{ plan.validity_days }} {{ t('plans.days') }}
                </span>
              </div>
              <div v-if="plan.group" class="flex items-center justify-between text-sm">
                <span class="text-gray-500 dark:text-dark-400">{{ t('plans.group') }}</span>
                <span class="font-medium text-gray-900 dark:text-white">
                  {{ plan.group.name }}
                </span>
              </div>
            </div>

            <!-- Purchase Button -->
            <button
              @click="handlePurchase(plan)"
              :disabled="purchasing"
              class="btn btn-primary w-full"
            >
              <Icon v-if="!purchasing" name="shoppingCart" size="md" class="mr-2" />
              <svg
                v-else
                class="-ml-1 mr-2 h-5 w-5 animate-spin"
                fill="none"
                viewBox="0 0 24 24"
              >
                <circle
                  class="opacity-25"
                  cx="12"
                  cy="12"
                  r="10"
                  stroke="currentColor"
                  stroke-width="4"
                ></circle>
                <path
                  class="opacity-75"
                  fill="currentColor"
                  d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                ></path>
              </svg>
              {{ purchasing ? t('plans.purchasing') : t('plans.purchase') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { plansAPI, ordersAPI } from '@/api'
import type { SubscriptionPlan } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const plans = ref<SubscriptionPlan[]>([])
const loading = ref(true)
const purchasing = ref(false)

async function loadPlans() {
  try {
    loading.value = true
    plans.value = await plansAPI.getPlans()
  } catch (error) {
    console.error('Failed to load plans:', error)
    appStore.showError(t('plans.failedToLoad'))
  } finally {
    loading.value = false
  }
}

async function handlePurchase(plan: SubscriptionPlan) {
  try {
    purchasing.value = true
    const result = await ordersAPI.createOrder(plan.id)
    
    // 跳转到支付宝支付页面
    if (result.payment_url) {
      window.location.href = result.payment_url
    } else {
      appStore.showError(t('plans.paymentUrlMissing'))
    }
  } catch (error: any) {
    console.error('Failed to create order:', error)
    appStore.showError(error.response?.data?.detail || t('plans.failedToPurchase'))
  } finally {
    purchasing.value = false
  }
}

onMounted(() => {
  loadPlans()
})
</script>
