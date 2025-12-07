'use client'

import { useEffect, useState } from 'react'
import { walletAPI } from '@/lib/api/wallet'
import { profileAPI } from '@/lib/api/profile'
import apiClient from '@/lib/api/client'

interface Wallet {
  id: string
  walletId: string
  publicKey: string
  createdAt: string
}

interface Profile {
  id: string
  email: string
  name: string
  cnic: string
  emailVerified: boolean
  walletId?: string
}

export default function WalletPage() {
  const [wallet, setWallet] = useState<Wallet | null>(null)
  const [profile, setProfile] = useState<Profile | null>(null)
  const [loading, setLoading] = useState(true)
  const [generating, setGenerating] = useState(false)

  useEffect(() => {
    fetchData()
  }, [])

  const fetchData = async () => {
    try {
      const [walletData, profileData] = await Promise.all([
        walletAPI.getWallet().catch(() => null),
        profileAPI.getProfile(),
      ])
      setWallet(walletData)
      setProfile(profileData)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleGenerateWallet = async () => {
    setGenerating(true)
    try {
      const newWallet = await walletAPI.generateWallet()
      setWallet(newWallet)
      await fetchData()
    } catch (error: any) {
      alert(error.response?.data?.error || 'Failed to generate wallet')
    } finally {
      setGenerating(false)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">Loading...</div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold text-gray-900">Wallet Profile</h1>

      <div className="bg-white shadow rounded-lg">
        <div className="px-4 py-5 sm:p-6">
          <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">Profile Information</h3>
          <dl className="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
            <div>
              <dt className="text-sm font-medium text-gray-500">Name</dt>
              <dd className="mt-1 text-sm text-gray-900">{profile?.name || 'N/A'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-gray-500">Email</dt>
              <dd className="mt-1 text-sm text-gray-900">{profile?.email || 'N/A'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-gray-500">CNIC</dt>
              <dd className="mt-1 text-sm text-gray-900">{profile?.cnic || 'N/A'}</dd>
            </div>
            <div>
              <dt className="text-sm font-medium text-gray-500">Email Verified</dt>
              <dd className="mt-1">
                <span className={`px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${
                  profile?.emailVerified ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'
                }`}>
                  {profile?.emailVerified ? 'Verified' : 'Not Verified'}
                </span>
              </dd>
            </div>
          </dl>
        </div>
      </div>

      <div className="bg-white shadow rounded-lg">
        <div className="px-4 py-5 sm:p-6">
          <div className="flex justify-between items-center mb-4">
            <h3 className="text-lg leading-6 font-medium text-gray-900">Wallet Information</h3>
            {!wallet && (
              <button
                onClick={handleGenerateWallet}
                disabled={generating}
                className="bg-blue-600 text-white px-4 py-2 rounded-lg hover:bg-blue-700 disabled:opacity-50"
              >
                {generating ? 'Generating...' : 'Generate Wallet'}
              </button>
            )}
          </div>

          {wallet ? (
            <dl className="grid grid-cols-1 gap-x-4 gap-y-6">
              <div>
                <dt className="text-sm font-medium text-gray-500">Wallet ID</dt>
                <dd className="mt-1 text-sm font-mono text-gray-900 break-all">{wallet.walletId}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-gray-500">Public Key</dt>
                <dd className="mt-1 text-sm font-mono text-gray-900 break-all">{wallet.publicKey}</dd>
              </div>
              <div>
                <dt className="text-sm font-medium text-gray-500">Created At</dt>
                <dd className="mt-1 text-sm text-gray-900">
                  {new Date(wallet.createdAt).toLocaleString()}
                </dd>
              </div>
            </dl>
          ) : (
            <div className="text-center py-8">
              <p className="text-gray-500 mb-4">No wallet found. Generate one to get started.</p>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

