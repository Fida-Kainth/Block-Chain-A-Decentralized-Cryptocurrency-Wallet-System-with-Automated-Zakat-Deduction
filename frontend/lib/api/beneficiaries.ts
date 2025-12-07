import apiClient from './client'

export interface Beneficiary {
  id: string
  user_id: string
  name: string
  wallet_id: string
  description: string
  created_at: string
}

export const beneficiariesAPI = {
  getBeneficiaries: async (): Promise<Beneficiary[]> => {
    const response = await apiClient.get('/api/beneficiaries')
    return response.data || []
  },

  addBeneficiary: async (data: {
    name: string
    wallet_id: string
    description?: string
  }): Promise<Beneficiary> => {
    const response = await apiClient.post('/api/beneficiaries', data)
    return response.data
  },

  deleteBeneficiary: async (id: string) => {
    await apiClient.delete(`/api/beneficiaries/${id}`)
  },
}

