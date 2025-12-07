import apiClient from './client'

export interface Transaction {
  id: string
  inputs: any[]
  outputs: any[]
  signature: string
  timestamp: number
  from_wallet_id: string
  tx_type: string
}

export interface TransactionLog {
  id: string
  wallet_id: string
  tx_id: string
  tx_type: string
  amount: number
  block_hash?: string
  block_index?: number
  status: string
  notes?: string
  created_at: string
}

export const transactionsAPI = {
  getHistory: async (): Promise<TransactionLog[]> => {
    const response = await apiClient.get('/api/reports/wallet-history')
    return response.data.transactions || []
  },

  createTransaction: async (data: {
    from_wallet_id: string
    private_key: string
    inputs: any[]
    outputs: any[]
  }) => {
    const response = await apiClient.post('/api/blockchain/transactions', data)
    return response.data
  },
}

