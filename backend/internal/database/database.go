package database

import (
	"blockchain-zakat-backend/internal/config"
)

type Database interface {
	// User operations
	CreateUser(user *User) error
	GetUserByID(userID string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	UpdateUser(userID string, updates map[string]interface{}) error

	// Wallet operations
	CreateWallet(wallet *Wallet) error
	GetWalletByUserID(userID string) (*Wallet, error)

	// Beneficiary operations
	GetBeneficiaries(userID string) ([]*Beneficiary, error)
	AddBeneficiary(beneficiary *Beneficiary) error
	DeleteBeneficiary(beneficiaryID string) error

	// Zakat operations
	GetZakatHistory(userID string) ([]*ZakatRecord, error)
	RecordZakat(record *ZakatRecord) error

	// Auth logs
	LogAuthEvent(event *AuthLog) error
	GetAuthLogs(userID string) ([]*AuthLog, error)

	// System logs
	LogSystemEvent(event *SystemLog) error
	GetSystemLogs(eventType string, limit int) ([]*SystemLog, error)

	// Transaction logs
	LogTransaction(log *TransactionLog) error
	GetTransactionLogs(walletID string, txType string, limit int) ([]*TransactionLog, error)
}

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CNIC      string `json:"cnic"`
	EmailVerified bool `json:"email_verified"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type Wallet struct {
	ID           string `json:"id"`
	UserID       string `json:"user_id"`
	WalletID     string `json:"wallet_id"`
	PublicKey    string `json:"public_key"`
	EncryptedPrivateKey string `json:"encrypted_private_key"`
	CreatedAt    string `json:"created_at"`
}

type Beneficiary struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	WalletID    string `json:"wallet_id"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

type ZakatRecord struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Amount      float64 `json:"amount"`
	BeneficiaryID string `json:"beneficiary_id,omitempty"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

type AuthLog struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	EventType string `json:"event_type"` // "login", "otp_failure", "otp_success", etc.
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

type SystemLog struct {
	ID        string `json:"id"`
	EventType string `json:"event_type"` // "invalid_wallet_id", "signature_failure", "rejected_transaction", "mining_event"
	Severity  string `json:"severity"`   // "info", "warning", "error"
	Message   string `json:"message"`
	Context   string `json:"context"`
	IPAddress string `json:"ip_address"`
	CreatedAt string `json:"created_at"`
}

type TransactionLog struct {
	ID        string  `json:"id"`
	WalletID  string  `json:"wallet_id"`
	TxID      string  `json:"tx_id"`
	TxType    string  `json:"tx_type"` // "sent", "received", "mined", "zakat_deduction"
	Amount    float64 `json:"amount"`
	BlockHash string  `json:"block_hash,omitempty"`
	BlockIndex int64  `json:"block_index,omitempty"`
	IPAddress string  `json:"ip_address,omitempty"`
	Status    string  `json:"status"` // "pending", "confirmed", "failed"
	Notes     string  `json:"notes,omitempty"`
	CreatedAt string  `json:"created_at"`
}

// NewDatabase creates a new database instance based on configuration
func NewDatabase(cfg *config.Config) (Database, error) {
	// TODO: Implement database initialization based on DATABASE_TYPE
	// Switch between Firestore, Supabase, Neon, MongoDB Atlas
	switch cfg.DatabaseType {
	case "firestore":
		return NewFirestoreDB(cfg)
	case "supabase":
		return NewSupabaseDB(cfg)
	case "neon":
		return NewNeonDB(cfg)
	case "mongodb":
		return NewMongoDB(cfg)
	default:
		return NewFirestoreDB(cfg)
	}
}

