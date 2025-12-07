package logging

import (
	"blockchain-zakat-backend/internal/database"
	"fmt"
	"time"
)

// SystemLogger handles system-wide logging
type SystemLogger struct {
	db database.Database
}

// NewSystemLogger creates a new system logger
func NewSystemLogger(db database.Database) *SystemLogger {
	return &SystemLogger{db: db}
}

// LogInvalidWalletID logs an invalid wallet ID event
func (sl *SystemLogger) LogInvalidWalletID(walletID string, context string, ipAddress string) {
	logEntry := &database.SystemLog{
		EventType: "invalid_wallet_id",
		Severity:  "warning",
		Message:   "Invalid wallet ID detected: " + walletID,
		Context:   context,
		IPAddress: ipAddress,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	sl.db.LogSystemEvent(logEntry)
}

// LogSignatureFailure logs a signature verification failure
func (sl *SystemLogger) LogSignatureFailure(txID string, walletID string, reason string, ipAddress string) {
	logEntry := &database.SystemLog{
		EventType: "signature_failure",
		Severity:  "error",
		Message:   "Signature verification failed for transaction: " + txID,
		Context:   "wallet_id: " + walletID + ", reason: " + reason,
		IPAddress: ipAddress,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	sl.db.LogSystemEvent(logEntry)
}

// LogRejectedTransaction logs a rejected transaction
func (sl *SystemLogger) LogRejectedTransaction(txID string, reason string, ipAddress string) {
	logEntry := &database.SystemLog{
		EventType: "rejected_transaction",
		Severity:  "warning",
		Message:   "Transaction rejected: " + txID,
		Context:   "reason: " + reason,
		IPAddress: ipAddress,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	sl.db.LogSystemEvent(logEntry)
}

// LogMiningEvent logs a mining event
func (sl *SystemLogger) LogMiningEvent(blockIndex int64, blockHash string, txCount int, minerWalletID string) {
	logEntry := &database.SystemLog{
		EventType: "mining_event",
		Severity:  "info",
		Message:   "Block mined successfully",
		Context:   "block_index: " + fmt.Sprintf("%d", blockIndex) + ", transactions: " + fmt.Sprintf("%d", txCount) + ", miner: " + minerWalletID,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	sl.db.LogSystemEvent(logEntry)
}

// LogError logs a general error
func (sl *SystemLogger) LogError(eventType string, message string, context string, ipAddress string) {
	logEntry := &database.SystemLog{
		EventType: eventType,
		Severity:  "error",
		Message:   message,
		Context:   context,
		IPAddress: ipAddress,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	sl.db.LogSystemEvent(logEntry)
}

