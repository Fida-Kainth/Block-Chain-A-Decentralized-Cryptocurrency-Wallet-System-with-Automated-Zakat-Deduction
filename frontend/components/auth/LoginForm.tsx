'use client'

import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { authAPI } from '@/lib/api/auth'

interface LoginFormData {
  email: string
}

export default function LoginForm() {
  const [otpSent, setOtpSent] = useState(false)
  const [otp, setOtp] = useState('')
  const [loading, setLoading] = useState(false)
  const { register, handleSubmit, formState: { errors } } = useForm<LoginFormData>()

  const onSubmit = async (data: LoginFormData) => {
    setLoading(true)
    try {
      await authAPI.login(data)
      setOtpSent(true)
    } catch (error) {
      console.error('Login error:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleOTPVerify = async () => {
    setLoading(true)
    try {
      const response = await authAPI.verifyOTP({
        email: '', // TODO: Get from form state
        otp,
      })
      localStorage.setItem('token', response.token)
      window.location.href = '/dashboard'
    } catch (error) {
      console.error('OTP verification error:', error)
    } finally {
      setLoading(false)
    }
  }

  if (otpSent) {
    return (
      <div className="space-y-4">
        <input
          type="text"
          placeholder="Enter OTP"
          value={otp}
          onChange={(e) => setOtp(e.target.value)}
          className="w-full px-4 py-2 border rounded"
        />
        <button
          onClick={handleOTPVerify}
          disabled={loading}
          className="w-full bg-primary-600 text-white py-2 rounded hover:bg-primary-700"
        >
          {loading ? 'Verifying...' : 'Verify OTP'}
        </button>
      </div>
    )
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      <div>
        <input
          type="email"
          placeholder="Email"
          {...register('email', { required: 'Email is required' })}
          className="w-full px-4 py-2 border rounded"
        />
        {errors.email && (
          <p className="text-red-500 text-sm mt-1">{errors.email.message}</p>
        )}
      </div>
      <button
        type="submit"
        disabled={loading}
        className="w-full bg-primary-600 text-white py-2 rounded hover:bg-primary-700"
      >
        {loading ? 'Sending OTP...' : 'Send OTP'}
      </button>
    </form>
  )
}

