import apiClient from './client'

export interface Wallet {
  id: string
  walletId: string
  publicKey: string
  createdAt: string
}

export const walletAPI = {
  getWallet: async (): Promise<Wallet> => {
    const response = await apiClient.get('/api/wallet')
    return response.data
  },

  generateWallet: async (): Promise<Wallet> => {
    const response = await apiClient.post('/api/wallet/generate')
    return response.data
  },
}

