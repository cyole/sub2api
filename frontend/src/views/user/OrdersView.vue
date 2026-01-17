<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Page Header -->
      <div>
        <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
          {{ t('orders.title') }}
        </h1>
        <p class="mt-2 text-sm text-gray-500 dark:text-dark-400">
          {{ t('orders.description') }}
        </p>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="orders.length === 0" class="card p-12 text-center">
        <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 dark:bg-dark-700">
          <Icon name="receipt" size="xl" class="text-gray-400" />
        </div>
        <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('orders.noOrders') }}
        </h3>
        <p class="text-gray-500 dark:text-dark-400">
          {{ t('orders.noOrdersDesc') }}
        </p>
      </div>

      <!-- Orders List -->
      <div v-else class="space-y-4">
        <div v-for="order in orders" :key="order.id" class="card overflow-hidden">
          <div class="p-6">
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <div class="flex items-center gap-3">
                  <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ order.plan?.name || t('orders.plan') }} #{{ order.plan_id }}
                  </h3>
                  <span :class="[
                    'badge',
                    order.status === 'paid'
                      ? 'badge-success'
                      : order.status === 'pending'
                        ? 'badge-warning'
                        : order.status === 'failed'
                          ? 'badge-danger'
                          : 'badge-gray'
                  ]">
                    {{ t(`orders.status.${order.status}`) }}
                  </span>
                </div>
                <div class="mt-2 space-y-1 text-sm text-gray-500 dark:text-dark-400">
                  <div class="flex items-center gap-2">
                    <Icon name="hashtag" size="sm" />
                    <span>{{ t('orders.orderNo') }}: {{ order.order_no }}</span>
                  </div>
                  <div class="flex items-center gap-2">
                    <Icon name="currencyDollar" size="sm" />
                    <span>{{ t('orders.amount') }}: ¥{{ order.amount_cny.toFixed(2) }}</span>
                  </div>
                  <div class="flex items-center gap-2">
                    <Icon name="clock" size="sm" />
                    <span>{{ t('orders.createdAt') }}: {{ formatDateTime(order.created_at) }}</span>
                  </div>
                  <div v-if="order.paid_at" class="flex items-center gap-2">
                    <Icon name="checkCircle" size="sm" />
                    <span>{{ t('orders.paidAt') }}: {{ formatDateTime(order.paid_at) }}</span>
                  </div>
                  <div v-if="order.payment_trade_no" class="flex items-center gap-2">
                    <Icon name="receipt" size="sm" />
                    <span>{{ t('orders.tradeNo') }}: {{ order.payment_trade_no }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { ordersAPI } from '@/api'
import type { Order } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const appStore = useAppStore()

const orders = ref<Order[]>([])
const loading = ref(true)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

async function loadOrders() {
  try {
    loading.value = true
    const result = await ordersAPI.listOrders(page.value, pageSize.value)
    orders.value = result.orders
    if (result.pagination) {
      total.value = result.pagination.total
    }
  } catch (error) {
    console.error('Failed to load orders:', error)
    appStore.showError(t('orders.failedToLoad'))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadOrders()
})
</script>
