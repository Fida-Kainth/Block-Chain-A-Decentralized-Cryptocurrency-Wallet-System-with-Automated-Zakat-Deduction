package blockchain

import (
	"blockchain-zakat-backend/internal/database"
	"fmt"
	"sync"
)

// Service manages the blockchain instance and database persistence
type Service struct {
	blockchain *Blockchain
	db         database.BlockchainDB
	mu         sync.RWMutex
}

// NewService creates a new blockchain service
func NewService(db database.BlockchainDB, difficulty int, miningReward float64) (*Service, error) {
	service := &Service{
		db: db,
	}

	// Try to load blockchain from database
	blocks, err := db.GetAllBlocks()
	if err != nil || len(blocks) == 0 {
		// Create new blockchain
		service.blockchain = NewBlockchain(difficulty, miningReward)
		// Save genesis block
		genesisBlock := service.blockchain.GetLatestBlock()
		if err := db.SaveBlock(genesisBlock); err != nil {
			return nil, err
		}
	} else {
		// Load blockchain from database
		service.blockchain = &Blockchain{
			Chain:        blocks,
			Difficulty:   difficulty,
			PendingTxs:   []*Transaction{},
			UTXOs:        make(map[string]*UTXO),
			MiningReward: miningReward,
		}

		// Load pending transactions
		pendingTxs, err := db.GetPendingTransactions()
		if err == nil {
			service.blockchain.PendingTxs = pendingTxs
		}

		// Rebuild UTXOs from database
		utxos, err := db.GetAllUTXOs()
		if err == nil {
			for _, utxo := range utxos {
				service.blockchain.UTXOs[utxo.ID] = utxo
			}
		} else {
			// Revalidate UTXOs from blockchain
			service.blockchain.RevalidateUTXOs()
		}
	}

	return service, nil
}

// GetBlockchain returns the blockchain instance
func (s *Service) GetBlockchain() *Blockchain {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.blockchain
}

// AddTransaction adds a transaction to the pending pool
func (s *Service) AddTransaction(tx *Transaction) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.blockchain.AddTransaction(tx); err != nil {
		return err
	}

	// Persist pending transaction
	return s.db.SaveTransaction(tx)
}

// MinePendingTransactions mines pending transactions
func (s *Service) MinePendingTransactions(minerWalletID string) (*Block, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	block := s.blockchain.MinePendingTransactions(minerWalletID)

	// Persist block
	if err := s.db.SaveBlock(block); err != nil {
		return nil, err
	}

	// Persist transactions
	for _, tx := range block.Transactions {
		if err := s.db.SaveTransaction(tx); err != nil {
			return nil, err
		}
	}

	// Update UTXOs in database
	for _, tx := range block.Transactions {
		// Remove spent UTXOs
		for _, input := range tx.Inputs {
			if err := s.db.DeleteUTXO(input.UTXOID); err != nil {
				// Log error but continue
			}
		}

		// Add new UTXOs
		for i, output := range tx.Outputs {
			utxoID := tx.ID + "-" + fmt.Sprintf("%d", i)
			utxo := &UTXO{
				ID:        utxoID,
				TxID:      tx.ID,
				OutputIdx: i,
				WalletID:  output.WalletID,
				Amount:    output.Amount,
				Spent:     false,
			}
			if err := s.db.SaveUTXO(utxo); err != nil {
				return nil, err
			}
		}
	}

	// Clear pending transactions from database
	if err := s.db.ClearPendingTransactions(); err != nil {
		return nil, err
	}

	return block, nil
}

// GetBalance gets the balance for a wallet
func (s *Service) GetBalance(walletID string) float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.blockchain.GetBalance(walletID)
}

// GetUTXOsForWallet gets UTXOs for a wallet
func (s *Service) GetUTXOsForWallet(walletID string) ([]*UTXO, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Get from database for accuracy
	return s.db.GetUTXOsByWalletID(walletID)
}

// GetLatestBlock returns the latest block
func (s *Service) GetLatestBlock() *Block {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.blockchain.GetLatestBlock()
}

// GetBlockByIndex returns a block by index
func (s *Service) GetBlockByIndex(index int64) (*Block, error) {
	return s.db.GetBlockByIndex(index)
}

// GetAllBlocks returns all blocks
func (s *Service) GetAllBlocks() ([]*Block, error) {
	return s.db.GetAllBlocks()
}

// GetPendingTransactions returns pending transactions
func (s *Service) GetPendingTransactions() []*Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.blockchain.PendingTxs
}

// ValidateBlockchain validates the entire blockchain
func (s *Service) ValidateBlockchain() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.blockchain.IsValid()
}

// RevalidateUTXOs revalidates all UTXOs
func (s *Service) RevalidateUTXOs() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.blockchain.RevalidateUTXOs()

	// Persist updated UTXOs
	for _, utxo := range s.blockchain.UTXOs {
		if err := s.db.SaveUTXO(utxo); err != nil {
			return err
		}
	}

	return nil
}

// CreateTransaction creates and signs a transaction
func (s *Service) CreateTransaction(fromWalletID, privateKeyHex string, inputs []*TxInput, outputs []*TxOutput) (*Transaction, error) {
	tx := NewTransaction(fromWalletID, inputs, outputs)

	// Sign transaction
	if err := tx.Sign(privateKeyHex); err != nil {
		return nil, err
	}

	// Validate transaction
	if err := tx.Validate(); err != nil {
		return nil, err
	}

	return tx, nil
}

