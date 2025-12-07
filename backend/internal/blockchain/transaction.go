package blockchain

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrInvalidSignature = errors.New("invalid transaction signature")
	ErrInvalidWalletID  = errors.New("invalid wallet ID")
	ErrUTXONotFound     = errors.New("UTXO not found")
	ErrDoubleSpend      = errors.New("double spend detected")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

// Transaction represents a blockchain transaction
type Transaction struct {
	ID          string     `json:"id"`
	Inputs      []*TxInput `json:"inputs"`
	Outputs    []*TxOutput `json:"outputs"`
	Signature   string     `json:"signature"`
	Timestamp   int64      `json:"timestamp"`
	FromWalletID string    `json:"from_wallet_id"`
	TxType      string     `json:"tx_type"` // "transfer", "zakat_deduction", "reward", etc.
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// TxInput represents a transaction input (UTXO reference)
type TxInput struct {
	UTXOID   string `json:"utxo_id"`
	OutputIdx int   `json:"output_idx"`
}

// TxOutput represents a transaction output
type TxOutput struct {
	WalletID string  `json:"wallet_id"`
	Amount   float64 `json:"amount"`
}

// NewTransaction creates a new transaction
func NewTransaction(fromWalletID string, inputs []*TxInput, outputs []*TxOutput) *Transaction {
	tx := &Transaction{
		Inputs:      inputs,
		Outputs:     outputs,
		Timestamp:   time.Now().Unix(),
		FromWalletID: fromWalletID,
		TxType:      "transfer",
		Metadata:    make(map[string]interface{}),
	}
	tx.ID = tx.calculateID()
	return tx
}

// NewZakatTransaction creates a new Zakat deduction transaction
func NewZakatTransaction(fromWalletID string, inputs []*TxInput, outputs []*TxOutput, zakatAmount float64) *Transaction {
	tx := &Transaction{
		Inputs:      inputs,
		Outputs:     outputs,
		Timestamp:   time.Now().Unix(),
		FromWalletID: fromWalletID,
		TxType:      "zakat_deduction",
		Metadata:    map[string]interface{}{
			"zakat_amount": zakatAmount,
			"zakat_rate": 0.025,
		},
	}
	tx.ID = tx.calculateID()
	return tx
}

// calculateID calculates the transaction ID
func (tx *Transaction) calculateID() string {
	data := struct {
		Inputs    []*TxInput  `json:"inputs"`
		Outputs   []*TxOutput `json:"outputs"`
		Timestamp int64       `json:"timestamp"`
		FromWalletID string   `json:"from_wallet_id"`
		TxType    string      `json:"tx_type"`
	}{
		Inputs:      tx.Inputs,
		Outputs:     tx.Outputs,
		Timestamp:   tx.Timestamp,
		FromWalletID: tx.FromWalletID,
		TxType:      tx.TxType,
	}

	jsonData, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

// Sign signs the transaction with a private key
func (tx *Transaction) Sign(privateKeyHex string) error {
	privateKey, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return err
	}

	if len(privateKey) != ed25519.PrivateKeySize {
		return errors.New("invalid private key size")
	}

	// Sign the transaction ID
	signature := ed25519.Sign(privateKey, []byte(tx.ID))
	tx.Signature = hex.EncodeToString(signature)

	return nil
}

// Verify verifies the transaction signature
func (tx *Transaction) Verify(publicKeyHex string) bool {
	publicKey, err := hex.DecodeString(publicKeyHex)
	if err != nil {
		return false
	}

	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}

	signature, err := hex.DecodeString(tx.Signature)
	if err != nil {
		return false
	}

	return ed25519.Verify(publicKey, []byte(tx.ID), signature)
}

// Validate validates the transaction structure
func (tx *Transaction) Validate() error {
	if tx.ID == "" {
		return errors.New("transaction ID is required")
	}

	if len(tx.Inputs) == 0 {
		return errors.New("transaction must have at least one input")
	}

	if len(tx.Outputs) == 0 {
		return errors.New("transaction must have at least one output")
	}

	if tx.FromWalletID == "" {
		return errors.New("from wallet ID is required")
	}

	// Validate wallet ID format
	if !ValidateWalletID(tx.FromWalletID) {
		return ErrInvalidWalletID
	}

	// Validate outputs
	for _, output := range tx.Outputs {
		if output.Amount <= 0 {
			return errors.New("output amount must be positive")
		}
		if !ValidateWalletID(output.WalletID) {
			return ErrInvalidWalletID
		}
	}

	return nil
}

// ValidateWalletID validates wallet ID format
func ValidateWalletID(walletID string) bool {
	if len(walletID) != 64 {
		return false
	}
	_, err := hex.DecodeString(walletID)
	return err == nil
}

// NewRewardTransaction creates a mining reward transaction
func NewRewardTransaction(minerWalletID string, amount float64) *Transaction {
	output := &TxOutput{
		WalletID: minerWalletID,
		Amount:   amount,
	}

	tx := &Transaction{
		Outputs:     []*TxOutput{output},
		Timestamp:   time.Now().Unix(),
		FromWalletID: "system",
		Inputs:      []*TxInput{}, // Reward transactions have no inputs
	}
	tx.ID = tx.calculateID()
	// Reward transactions don't need signatures
	tx.Signature = "reward"
	return tx
}

