import apiClient from './client'

export interface Profile {
  id: string
  email: string
  name: string
  cnic: string
  emailVerified: boolean
  walletId?: string
}

export interface UpdateProfileRequest {
  name?: string
  email?: string
  cnic?: string
}

export const profileAPI = {
  getProfile: async (): Promise<Profile> => {
    const response = await apiClient.get('/api/profile')
    return response.data
  },

  updateProfile: async (data: UpdateProfileRequest): Promise<Profile> => {
    const response = await apiClient.put('/api/profile', data)
    return response.data
  },
}

