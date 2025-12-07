package logging

import (
	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/database"
	"time"
)

// TransactionLogger handles transaction logging
type TransactionLogger struct {
	db database.Database
}

// NewTransactionLogger creates a new transaction logger
func NewTransactionLogger(db database.Database) *TransactionLogger {
	return &TransactionLogger{db: db}
}

// LogSentTransaction logs a sent transaction
func (tl *TransactionLogger) LogSentTransaction(tx *blockchain.Transaction, walletID string, ipAddress string, status string) {
	logEntry := &database.TransactionLog{
		WalletID:  walletID,
		TxID:      tx.ID,
		TxType:    "sent",
		Amount:    tl.calculateTotalOutput(tx),
		IPAddress: ipAddress,
		Status:    status,
		Notes:     "Transaction sent",
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	tl.db.LogTransaction(logEntry)
}

// LogReceivedTransaction logs a received transaction
func (tl *TransactionLogger) LogReceivedTransaction(tx *blockchain.Transaction, walletID string, amount float64, blockHash string, blockIndex int64) {
	logEntry := &database.TransactionLog{
		WalletID:   walletID,
		TxID:       tx.ID,
		TxType:     "received",
		Amount:     amount,
		BlockHash:  blockHash,
		BlockIndex: blockIndex,
		Status:     "confirmed",
		Notes:      "Transaction received",
		CreatedAt:  time.Now().Format(time.RFC3339),
	}
	tl.db.LogTransaction(logEntry)
}

// LogMinedTransaction logs a mined transaction
func (tl *TransactionLogger) LogMinedTransaction(tx *blockchain.Transaction, blockHash string, blockIndex int64, minerWalletID string) {
	logEntry := &database.TransactionLog{
		WalletID:   minerWalletID,
		TxID:       tx.ID,
		TxType:     "mined",
		Amount:     0, // Mining reward is separate
		BlockHash:  blockHash,
		BlockIndex: blockIndex,
		Status:     "confirmed",
		Notes:      "Transaction mined in block",
		CreatedAt:  time.Now().Format(time.RFC3339),
	}
	tl.db.LogTransaction(logEntry)
}

// LogZakatTransaction logs a Zakat deduction transaction
func (tl *TransactionLogger) LogZakatTransaction(tx *blockchain.Transaction, walletID string, amount float64, blockHash string, blockIndex int64) {
	logEntry := &database.TransactionLog{
		WalletID:   walletID,
		TxID:       tx.ID,
		TxType:     "zakat_deduction",
		Amount:     amount,
		BlockHash:  blockHash,
		BlockIndex: blockIndex,
		Status:     "confirmed",
		Notes:      "Monthly Zakat deduction (2.5%)",
		CreatedAt:  time.Now().Format(time.RFC3339),
	}
	tl.db.LogTransaction(logEntry)
}

// calculateTotalOutput calculates total output amount
func (tl *TransactionLogger) calculateTotalOutput(tx *blockchain.Transaction) float64 {
	total := 0.0
	for _, output := range tx.Outputs {
		total += output.Amount
	}
	return total
}

