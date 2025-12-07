package server

import (
	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/config"
	"blockchain-zakat-backend/internal/database"
	"blockchain-zakat-backend/internal/handlers"
	"blockchain-zakat-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router            *gin.Engine
	config            *config.Config
	blockchainService *blockchain.Service
	db                database.Database
}

func New(cfg *config.Config, bcService *blockchain.Service, db database.Database) *Server {
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())
	router.Use(middleware.RateLimiter())

	// Health check
	router.GET("/health", handlers.HealthCheck)

	// Auth routes
	auth := router.Group("/api/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.POST("/verify-otp", handlers.VerifyOTP)
		auth.POST("/resend-otp", handlers.ResendOTP)
		auth.GET("/google", handlers.GoogleOAuth)
		auth.GET("/google/callback", handlers.GoogleOAuthCallback)
	}

	// Blockchain routes (public read access)
	blockchainGroup := router.Group("/api/blockchain")
	{
		blockchainHandler := handlers.NewBlockchainHandler(bcService, db)
		blockchainGroup.GET("/", blockchainHandler.GetBlockchain)
		blockchainGroup.GET("/blocks", blockchainHandler.GetAllBlocks)
		blockchainGroup.GET("/blocks/:index", blockchainHandler.GetBlock)
		blockchainGroup.GET("/pending", blockchainHandler.GetPendingTransactions)
	}

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthRequired())
	{
		blockchainHandler := handlers.NewBlockchainHandler(bcService, db)

		// User profile
		protected.GET("/profile", handlers.GetProfile)
		protected.PUT("/profile", handlers.UpdateProfile)

		// Wallet
		protected.GET("/wallet", handlers.GetWallet)
		protected.POST("/wallet/generate", handlers.GenerateWallet)

		// Beneficiaries
		protected.GET("/beneficiaries", handlers.GetBeneficiaries)
		protected.POST("/beneficiaries", handlers.AddBeneficiary)
		protected.DELETE("/beneficiaries/:id", handlers.DeleteBeneficiary)

		// Zakat tracking
		protected.GET("/zakat", handlers.GetZakatHistory)
		protected.POST("/zakat", handlers.RecordZakat)

		// Zakat operations
		zakatHandler := handlers.NewZakatHandler(bcService, nil, db) // TODO: Pass scheduler
		protected.POST("/zakat/process", zakatHandler.ProcessZakat)
		protected.GET("/zakat/eligibility", zakatHandler.GetZakatEligibility)

		// Blockchain operations
		protected.POST("/blockchain/transactions", blockchainHandler.CreateTransaction)
		protected.POST("/blockchain/mine", blockchainHandler.MineBlock)
		protected.GET("/blockchain/balance", blockchainHandler.GetBalance)
		protected.GET("/blockchain/utxos", blockchainHandler.GetUTXOs)
		protected.POST("/blockchain/revalidate-utxos", blockchainHandler.RevalidateUTXOs)

		// Reports
		reportsHandler := handlers.NewReportsHandler(bcService, db)
		protected.GET("/reports/monthly-summary", reportsHandler.GetMonthlyWalletSummary)
		protected.GET("/reports/zakat-history", reportsHandler.GetZakatHistory)
		protected.GET("/reports/wallet-history", reportsHandler.GetWalletBlockchainHistory)
		protected.GET("/reports/transaction-summary", reportsHandler.GetTransactionSummary)
		protected.GET("/reports/block-explorer", reportsHandler.GetBlockExplorer)

		// Logs
		logsHandler := handlers.NewLogsHandler(db)
		protected.GET("/logs", logsHandler.GetSystemLogs)
	}

	return &Server{
		router:            router,
		config:            cfg,
		blockchainService: bcService,
		db:                db,
	}
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

