import apiClient from './client'

export interface RegisterRequest {
  email: string
  name: string
  cnic: string
}

export interface LoginRequest {
  email: string
}

export interface VerifyOTPRequest {
  email: string
  otp: string
}

export interface AuthResponse {
  token: string
  user: {
    id: string
    email: string
    name: string
  }
}

export const authAPI = {
  register: async (data: RegisterRequest) => {
    const response = await apiClient.post('/api/auth/register', data)
    return response.data
  },

  login: async (data: LoginRequest) => {
    const response = await apiClient.post('/api/auth/login', data)
    return response.data
  },

  verifyOTP: async (data: VerifyOTPRequest): Promise<AuthResponse> => {
    const response = await apiClient.post('/api/auth/verify-otp', data)
    return response.data
  },

  resendOTP: async (email: string) => {
    const response = await apiClient.post('/api/auth/resend-otp', { email })
    return response.data
  },

  googleOAuth: () => {
    const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'
    window.location.href = `${apiUrl}/api/auth/google`
  },
}

