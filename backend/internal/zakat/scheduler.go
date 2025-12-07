package zakat

import (
	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/database"
	"log"
	"time"
)

// Scheduler manages automatic Zakat deductions
type Scheduler struct {
	blockchainService *blockchain.Service
	db                database.Database
	zakatPoolWalletID string
	running           bool
	stopChan          chan struct{}
}

// NewScheduler creates a new Zakat scheduler
func NewScheduler(bcService *blockchain.Service, db database.Database, zakatPoolWalletID string) *Scheduler {
	return &Scheduler{
		blockchainService: bcService,
		db:                db,
		zakatPoolWalletID: zakatPoolWalletID,
		stopChan:          make(chan struct{}),
	}
}

// Start starts the monthly Zakat scheduler
func (s *Scheduler) Start() {
	if s.running {
		return
	}
	s.running = true

	go s.run()
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	if !s.running {
		return
	}
	s.running = false
	close(s.stopChan)
}

// run executes the scheduler loop
func (s *Scheduler) run() {
	// Calculate next month's first day
	now := time.Now()
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	duration := nextMonth.Sub(now)

	// Wait until next month
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	// Run immediately on start (for testing, can be removed)
	s.processZakatDeductions()

	for {
		select {
		case <-ticker.C:
			s.processZakatDeductions()
			// Reset ticker for next month
			ticker.Reset(30 * 24 * time.Hour)
		case <-s.stopChan:
			return
		}
	}
}

// processZakatDeductions processes Zakat for all eligible wallets
func (s *Scheduler) processZakatDeductions() {
	log.Println("Starting monthly Zakat deduction process")

	// Get all wallets from database
	// Note: This requires a method to get all wallets
	// For now, we'll process wallets individually when needed

	// The actual processing will be triggered per wallet
	// This is a placeholder - actual implementation depends on database structure
}

// ProcessZakatForWallet processes Zakat deduction for a specific wallet
func (s *Scheduler) ProcessZakatForWallet(walletID string, userID string) error {
	// Get wallet balance
	balance := s.blockchainService.GetBalance(walletID)

	// Check eligibility (minimum threshold - Nisab)
	if !IsEligible(balance) {
		return ErrBelowNisab
	}

	// Calculate Zakat amount (2.5%)
	zakatAmount := CalculateZakat(balance)

	// Get UTXOs for the wallet
	utxos, err := s.blockchainService.GetUTXOsForWallet(walletID)
	if err != nil {
		return err
	}

	// Create transaction inputs from UTXOs
	inputs := make([]*blockchain.TxInput, 0)
	totalInput := 0.0

	for _, utxo := range utxos {
		if !utxo.Spent && totalInput < zakatAmount {
			inputs = append(inputs, &blockchain.TxInput{
				UTXOID:   utxo.ID,
				OutputIdx: utxo.OutputIdx,
			})
			totalInput += utxo.Amount
		}
	}

	if totalInput < zakatAmount {
		return ErrInsufficientBalance
	}

	// Create transaction outputs
	outputs := []*blockchain.TxOutput{
		{
			WalletID: s.zakatPoolWalletID,
			Amount:   zakatAmount,
		},
	}

	// Add change output if needed
	if totalInput > zakatAmount {
		change := totalInput - zakatAmount
		outputs = append(outputs, &blockchain.TxOutput{
			WalletID: walletID,
			Amount:   change,
		})
	}

	// Get wallet to sign transaction
	wallet, err := s.db.GetWalletByUserID(userID)
	if err != nil {
		return err
	}

	// Decrypt private key (this would need the user's password)
	// For now, we'll need to pass the decrypted key
	// In production, this should be handled securely

	// Create Zakat transaction
	tx := blockchain.NewZakatTransaction(walletID, inputs, outputs, zakatAmount)

	// Add transaction to pending pool
	if err := s.blockchainService.AddTransaction(tx); err != nil {
		return err
	}

	// Record Zakat in database
	zakatRecord := &database.ZakatRecord{
		UserID:      userID,
		Amount:      zakatAmount,
		WalletID:    walletID,
		Description: "Monthly Zakat deduction (2.5%)",
		CreatedAt:   time.Now().Format(time.RFC3339),
	}

	if err := s.db.RecordZakat(zakatRecord); err != nil {
		return err
	}

	// Log Zakat transaction
	s.logZakatTransaction(walletID, zakatAmount, tx.ID, "success")

	return nil
}

// logZakatTransaction logs a Zakat transaction
func (s *Scheduler) logZakatTransaction(walletID string, amount float64, txID string, status string) {
	logEntry := &database.TransactionLog{
		WalletID:  walletID,
		TxID:      txID,
		TxType:    "zakat_deduction",
		Amount:    amount,
		Status:    status,
		Notes:     "Monthly Zakat deduction (2.5%)",
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	s.db.LogTransaction(logEntry)
}

