'use client'

import { useState, useEffect } from 'react'
import { walletAPI } from '@/lib/api/wallet'
import apiClient from '@/lib/api/client'
import { transactionsAPI } from '@/lib/api/transactions'

export default function SendPage() {
  const [wallet, setWallet] = useState<any>(null)
  const [utxos, setUtxos] = useState<any[]>([])
  const [formData, setFormData] = useState({
    toWalletId: '',
    amount: '',
    privateKey: '',
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  useEffect(() => {
    fetchWalletData()
  }, [])

  const fetchWalletData = async () => {
    try {
      const [walletData, utxosData] = await Promise.all([
        walletAPI.getWallet(),
        apiClient.get('/api/blockchain/utxos').then(res => res.data.utxos || []),
      ])
      setWallet(walletData)
      setUtxos(utxosData)
    } catch (error) {
      console.error('Failed to fetch wallet data:', error)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    setSuccess('')

    try {
      const amount = parseFloat(formData.amount)
      if (isNaN(amount) || amount <= 0) {
        setError('Invalid amount')
        return
      }

      // Select UTXOs to spend
      let totalInput = 0
      const selectedInputs: any[] = []
      
      for (const utxo of utxos) {
        if (!utxo.spent && totalInput < amount) {
          selectedInputs.push({
            utxo_id: utxo.id,
            output_idx: utxo.output_idx,
          })
          totalInput += utxo.amount
        }
      }

      if (totalInput < amount) {
        setError('Insufficient balance')
        return
      }

      // Create outputs
      const outputs = [
        {
          wallet_id: formData.toWalletId,
          amount: amount,
        },
      ]

      // Add change output if needed
      if (totalInput > amount) {
        outputs.push({
          wallet_id: wallet.walletId,
          amount: totalInput - amount,
        })
      }

      await transactionsAPI.createTransaction({
        from_wallet_id: wallet.walletId,
        private_key: formData.privateKey,
        inputs: selectedInputs,
        outputs: outputs,
      })

      setSuccess('Transaction created successfully! It will be mined in the next block.')
      setFormData({ toWalletId: '', amount: '', privateKey: '' })
      await fetchWalletData()
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to create transaction')
    } finally {
      setLoading(false)
    }
  }

  const balance = utxos.reduce((sum, utxo) => sum + (utxo.spent ? 0 : utxo.amount), 0)

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold text-gray-900">Send Money</h1>

      <div className="bg-white shadow rounded-lg p-6">
        <div className="mb-4">
          <p className="text-sm text-gray-500">Available Balance</p>
          <p className="text-2xl font-bold text-gray-900">{balance.toFixed(2)}</p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-6">
          <div>
            <label htmlFor="toWalletId" className="block text-sm font-medium text-gray-700 mb-2">
              Recipient Wallet ID
            </label>
            <input
              id="toWalletId"
              type="text"
              value={formData.toWalletId}
              onChange={(e) => setFormData({ ...formData, toWalletId: e.target.value })}
              required
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent font-mono"
              placeholder="Enter 64-character wallet ID"
            />
          </div>

          <div>
            <label htmlFor="amount" className="block text-sm font-medium text-gray-700 mb-2">
              Amount
            </label>
            <input
              id="amount"
              type="number"
              step="0.01"
              min="0.01"
              value={formData.amount}
              onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
              required
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              placeholder="0.00"
            />
          </div>

          <div>
            <label htmlFor="privateKey" className="block text-sm font-medium text-gray-700 mb-2">
              Private Key (for signing)
            </label>
            <input
              id="privateKey"
              type="password"
              value={formData.privateKey}
              onChange={(e) => setFormData({ ...formData, privateKey: e.target.value })}
              required
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent font-mono"
              placeholder="Enter your private key"
            />
            <p className="mt-1 text-sm text-gray-500">
              Your private key is required to sign the transaction
            </p>
          </div>

          {error && (
            <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
              {error}
            </div>
          )}

          {success && (
            <div className="bg-green-50 border border-green-200 text-green-700 px-4 py-3 rounded">
              {success}
            </div>
          )}

          <button
            type="submit"
            disabled={loading || !wallet}
            className="w-full bg-blue-600 text-white py-2 px-4 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {loading ? 'Sending...' : 'Send Transaction'}
          </button>
        </form>
      </div>
    </div>
  )
}

