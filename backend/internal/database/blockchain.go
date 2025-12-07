package database

import (
	"blockchain-zakat-backend/internal/blockchain"
)

// BlockchainDB extends Database interface with blockchain-specific operations
type BlockchainDB interface {
	Database

	// Block operations
	SaveBlock(block *blockchain.Block) error
	GetBlockByIndex(index int64) (*blockchain.Block, error)
	GetLatestBlock() (*blockchain.Block, error)
	GetAllBlocks() ([]*blockchain.Block, error)

	// Transaction operations
	SaveTransaction(tx *blockchain.Transaction) error
	GetTransactionByID(txID string) (*blockchain.Transaction, error)
	GetPendingTransactions() ([]*blockchain.Transaction, error)
	ClearPendingTransactions() error

	// UTXO operations
	SaveUTXO(utxo *blockchain.UTXO) error
	GetUTXOByID(utxoID string) (*blockchain.UTXO, error)
	GetUTXOsByWalletID(walletID string) ([]*blockchain.UTXO, error)
	GetAllUTXOs() ([]*blockchain.UTXO, error)
	UpdateUTXO(utxoID string, updates map[string]interface{}) error
	DeleteUTXO(utxoID string) error
}

