/**
 * Subscription Plans API
 * API for fetching available subscription plans
 */

import { apiClient } from './client'
import type { SubscriptionPlan } from '@/types'

/**
 * Get list of available subscription plans
 */
export async function getPlans(): Promise<SubscriptionPlan[]> {
  const { data } = await apiClient.get<SubscriptionPlan[]>('/plans')
  return data
}

export default {
  getPlans
}
