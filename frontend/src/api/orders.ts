/**
 * Orders API
 * API for managing user orders
 */

import { apiClient } from './client'
import type { Order } from '@/types'

export interface CreateOrderRequest {
  plan_id: number
}

export interface CreateOrderResponse {
  order: Order
  payment_url: string
}

/**
 * Create a new order
 */
export async function createOrder(planId: number): Promise<CreateOrderResponse> {
  const { data } = await apiClient.post<CreateOrderResponse>('/orders', {
    plan_id: planId
  })
  return data
}

/**
 * Get order by order number
 */
export async function getOrder(orderNo: string): Promise<Order> {
  const { data } = await apiClient.get<Order>(`/orders/${orderNo}`)
  return data
}

/**
 * List user orders
 */
export async function listOrders(page: number = 1, pageSize: number = 20): Promise<{
  orders: Order[]
  pagination?: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
}> {
  const { data } = await apiClient.get<{
    orders: Order[]
    pagination?: {
      page: number
      page_size: number
      total: number
      total_pages: number
    }
  }>(`/orders?page=${page}&page_size=${pageSize}`)
  return data
}

export default {
  createOrder,
  getOrder,
  listOrders
}
