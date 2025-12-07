package main

import (
	"log"
	"os"
	"strconv"

	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/config"
	"blockchain-zakat-backend/internal/database"
	"blockchain-zakat-backend/internal/server"
	"blockchain-zakat-backend/internal/zakat"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Convert database to BlockchainDB
	blockchainDB, ok := db.(database.BlockchainDB)
	if !ok {
		log.Fatalf("Database does not implement BlockchainDB interface")
	}

	// Get blockchain configuration
	difficulty := 5 // Default difficulty (5 leading zeros)
	if diffStr := os.Getenv("BLOCKCHAIN_DIFFICULTY"); diffStr != "" {
		if diff, err := strconv.Atoi(diffStr); err == nil {
			difficulty = diff
		}
	}

	miningReward := 10.0 // Default mining reward
	if rewardStr := os.Getenv("MINING_REWARD"); rewardStr != "" {
		if reward, err := strconv.ParseFloat(rewardStr, 64); err == nil {
			miningReward = reward
		}
	}

	// Initialize blockchain service
	bcService, err := blockchain.NewService(blockchainDB, difficulty, miningReward)
	if err != nil {
		log.Fatalf("Failed to initialize blockchain: %v", err)
	}

	// Get or create Zakat Pool wallet ID
	zakatPoolWalletID := os.Getenv("ZAKAT_POOL_WALLET_ID")
	if zakatPoolWalletID == "" {
		// Generate a system wallet for Zakat Pool
		// In production, this should be created once and stored securely
		log.Println("Warning: ZAKAT_POOL_WALLET_ID not set, Zakat features may not work")
	} else {
		// Initialize and start Zakat scheduler
		zakatScheduler := zakat.NewScheduler(bcService, db, zakatPoolWalletID)
		zakatScheduler.Start()
		log.Println("Zakat scheduler started")
	}

	// Initialize server
	srv := server.New(cfg, bcService, db)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Blockchain difficulty: %d", difficulty)
	log.Printf("Mining reward: %.2f", miningReward)
	if err := srv.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

