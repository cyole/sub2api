/**
 * Payments API
 * API for payment-related operations
 */

import { apiClient } from './client'

/**
 * Process Alipay callback (internal use, not called from frontend)
 */
export async function processAlipayCallback(params: Record<string, string>): Promise<void> {
  await apiClient.post('/payments/alipay/callback', params)
}

export default {
  processAlipayCallback
}
