package blockchain

import (
	"fmt"
	"sync"
)

// Blockchain represents the blockchain
type Blockchain struct {
	Chain        []*Block
	Difficulty   int
	PendingTxs   []*Transaction
	UTXOs        map[string]*UTXO
	MiningReward float64
	mu           sync.RWMutex
}

// NewBlockchain creates a new blockchain with genesis block
func NewBlockchain(difficulty int, miningReward float64) *Blockchain {
	bc := &Blockchain{
		Chain:        []*Block{},
		Difficulty:   difficulty,
		PendingTxs:   []*Transaction{},
		UTXOs:        make(map[string]*UTXO),
		MiningReward: miningReward,
	}

	// Create genesis block
	genesisBlock := NewBlock(0, []*Transaction{}, "0")
	genesisBlock.Mine(difficulty)
	bc.Chain = append(bc.Chain, genesisBlock)

	return bc
}

// GetLatestBlock returns the latest block in the chain
func (bc *Blockchain) GetLatestBlock() *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	if len(bc.Chain) == 0 {
		return nil
	}
	return bc.Chain[len(bc.Chain)-1]
}

// AddBlock adds a new block to the chain
func (bc *Blockchain) AddBlock(block *Block) bool {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	latestBlock := bc.GetLatestBlock()
	if !block.IsValid(latestBlock, bc.Difficulty) {
		return false
	}

	bc.Chain = append(bc.Chain, block)

	// Process transactions and update UTXOs
	bc.processTransactions(block.Transactions)

	return true
}

// AddTransaction adds a transaction to the pending pool
func (bc *Blockchain) AddTransaction(tx *Transaction) error {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Validate transaction
	if err := bc.validateTransaction(tx); err != nil {
		return err
	}

	bc.PendingTxs = append(bc.PendingTxs, tx)
	return nil
}

// MinePendingTransactions mines pending transactions into a new block
func (bc *Blockchain) MinePendingTransactions(minerWalletID string) *Block {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Add mining reward transaction
	if bc.MiningReward > 0 {
		rewardTx := NewRewardTransaction(minerWalletID, bc.MiningReward)
		bc.PendingTxs = append(bc.PendingTxs, rewardTx)
	}

	// Create new block
	latestBlock := bc.GetLatestBlock()
	block := NewBlock(latestBlock.Index+1, bc.PendingTxs, latestBlock.Hash)
	block.Mine(bc.Difficulty)

	// Add block to chain
	bc.Chain = append(bc.Chain, block)

	// Process transactions
	bc.processTransactions(block.Transactions)

	// Clear pending transactions
	bc.PendingTxs = []*Transaction{}

	return block
}

// processTransactions processes transactions and updates UTXOs
func (bc *Blockchain) processTransactions(transactions []*Transaction) {
	for _, tx := range transactions {
		// Remove spent UTXOs
		for _, input := range tx.Inputs {
			delete(bc.UTXOs, input.UTXOID)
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
			bc.UTXOs[utxoID] = utxo
		}
	}
}

// validateTransaction validates a transaction
func (bc *Blockchain) validateTransaction(tx *Transaction) error {
	// Validate transaction structure
	if err := tx.Validate(); err != nil {
		return err
	}

	// Check for double spending
	for _, input := range tx.Inputs {
		utxo, exists := bc.UTXOs[input.UTXOID]
		if !exists {
			return ErrUTXONotFound
		}
		if utxo.Spent {
			return ErrDoubleSpend
		}
	}

	// Verify input amounts match output amounts
	inputTotal := 0.0
	for _, input := range tx.Inputs {
		utxo := bc.UTXOs[input.UTXOID]
		inputTotal += utxo.Amount
	}

	outputTotal := 0.0
	for _, output := range tx.Outputs {
		outputTotal += output.Amount
	}

	if inputTotal < outputTotal {
		return ErrInsufficientFunds
	}

	return nil
}

// GetBalance calculates balance for a wallet ID
func (bc *Blockchain) GetBalance(walletID string) float64 {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	balance := 0.0
	for _, utxo := range bc.UTXOs {
		if utxo.WalletID == walletID && !utxo.Spent {
			balance += utxo.Amount
		}
	}
	return balance
}

// GetUTXOsForWallet returns all UTXOs for a wallet
func (bc *Blockchain) GetUTXOsForWallet(walletID string) []*UTXO {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	var utxos []*UTXO
	for _, utxo := range bc.UTXOs {
		if utxo.WalletID == walletID && !utxo.Spent {
			utxos = append(utxos, utxo)
		}
	}
	return utxos
}

// IsValid validates the entire blockchain
func (bc *Blockchain) IsValid() bool {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	for i := 1; i < len(bc.Chain); i++ {
		currentBlock := bc.Chain[i]
		prevBlock := bc.Chain[i-1]

		if !currentBlock.IsValid(prevBlock, bc.Difficulty) {
			return false
		}
	}

	return true
}

// RevalidateUTXOs revalidates all UTXOs against the blockchain
func (bc *Blockchain) RevalidateUTXOs() {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	// Clear all UTXOs
	bc.UTXOs = make(map[string]*UTXO)

	// Rebuild UTXOs from all blocks (skip genesis)
	for i := 1; i < len(bc.Chain); i++ {
		block := bc.Chain[i]
		bc.processTransactions(block.Transactions)
	}
}

