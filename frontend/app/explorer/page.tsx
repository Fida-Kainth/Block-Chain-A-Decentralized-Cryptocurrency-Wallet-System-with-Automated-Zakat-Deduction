'use client'

import { useEffect, useState } from 'react'
import apiClient from '@/lib/api/client'

interface Block {
  index: number
  timestamp: number
  transactions: any[]
  prev_hash: string
  nonce: number
  hash: string
  merkle_root: string
}

export default function ExplorerPage() {
  const [blocks, setBlocks] = useState<Block[]>([])
  const [loading, setLoading] = useState(true)
  const [page, setPage] = useState(1)
  const [limit] = useState(20)

  useEffect(() => {
    fetchBlocks()
  }, [page])

  const fetchBlocks = async () => {
    try {
      const response = await apiClient.get('/api/reports/block-explorer', {
        params: { page, limit },
      })
      setBlocks(response.data.blocks || [])
    } catch (error) {
      console.error('Failed to fetch blocks:', error)
    } finally {
      setLoading(false)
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
      <h1 className="text-3xl font-bold text-gray-900">Block Explorer</h1>

      <div className="bg-white shadow rounded-lg overflow-hidden">
        <div className="px-4 py-5 sm:p-6">
          <div className="space-y-4">
            {blocks.map((block) => (
              <div key={block.index} className="border border-gray-200 rounded-lg p-4">
                <div className="flex justify-between items-start mb-2">
                  <h3 className="text-lg font-semibold text-gray-900">Block #{block.index}</h3>
                  <span className="text-sm text-gray-500">
                    {new Date(block.timestamp * 1000).toLocaleString()}
                  </span>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
                  <div>
                    <span className="font-medium text-gray-500">Hash:</span>
                    <p className="font-mono text-gray-900 break-all">{block.hash}</p>
                  </div>
                  <div>
                    <span className="font-medium text-gray-500">Previous Hash:</span>
                    <p className="font-mono text-gray-900 break-all">{block.prev_hash}</p>
                  </div>
                  <div>
                    <span className="font-medium text-gray-500">Merkle Root:</span>
                    <p className="font-mono text-gray-900 break-all">{block.merkle_root}</p>
                  </div>
                  <div>
                    <span className="font-medium text-gray-500">Nonce:</span>
                    <p className="font-mono text-gray-900">{block.nonce}</p>
                  </div>
                  <div>
                    <span className="font-medium text-gray-500">Transactions:</span>
                    <p className="text-gray-900">{block.transactions.length}</p>
                  </div>
                </div>
              </div>
            ))}
          </div>

          <div className="mt-4 flex justify-between">
            <button
              onClick={() => setPage(Math.max(1, page - 1))}
              disabled={page === 1}
              className="bg-gray-200 text-gray-700 px-4 py-2 rounded-lg hover:bg-gray-300 disabled:opacity-50"
            >
              Previous
            </button>
            <button
              onClick={() => setPage(page + 1)}
              disabled={blocks.length < limit}
              className="bg-gray-200 text-gray-700 px-4 py-2 rounded-lg hover:bg-gray-300 disabled:opacity-50"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

