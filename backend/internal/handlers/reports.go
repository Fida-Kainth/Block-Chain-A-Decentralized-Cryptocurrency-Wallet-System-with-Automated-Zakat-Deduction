package handlers

import (
	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/database"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type ReportsHandler struct {
	blockchainService *blockchain.Service
	db                database.Database
}

func NewReportsHandler(bcService *blockchain.Service, db database.Database) *ReportsHandler {
	return &ReportsHandler{
		blockchainService: bcService,
		db:                db,
	}
}

// GetMonthlyWalletSummary returns monthly wallet summary
func (h *ReportsHandler) GetMonthlyWalletSummary(c *gin.Context) {
	userID, _ := c.Get("userID")
	wallet, err := h.db.GetWalletByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	// Get month parameter (default to current month)
	month := c.Query("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	// Get transaction logs for the month
	logs, err := h.db.GetTransactionLogs(wallet.WalletID, "", 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transaction logs"})
		return
	}

	// Filter by month and calculate totals
	var sentTotal, receivedTotal, zakatTotal float64
	var transactions []database.TransactionLog

	for _, log := range logs {
		logTime, err := time.Parse(time.RFC3339, log.CreatedAt)
		if err == nil && logTime.Format("2006-01") == month {
			transactions = append(transactions, *log)
			switch log.TxType {
			case "sent":
				sentTotal += log.Amount
			case "received":
				receivedTotal += log.Amount
			case "zakat_deduction":
				zakatTotal += log.Amount
			}
		}
	}

	balance := h.blockchainService.GetBalance(wallet.WalletID)

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":    wallet.WalletID,
		"month":        month,
		"balance":      balance,
		"sent_total":   sentTotal,
		"received_total": receivedTotal,
		"zakat_total":  zakatTotal,
		"transactions": transactions,
		"transaction_count": len(transactions),
	})
}

// GetZakatHistory returns Zakat payment history
func (h *ReportsHandler) GetZakatHistory(c *gin.Context) {
	userID, _ := c.Get("userID")

	zakatHistory, err := h.db.GetZakatHistory(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get Zakat history"})
		return
	}

	// Calculate total Zakat paid
	totalZakat := 0.0
	for _, record := range zakatHistory {
		totalZakat += record.Amount
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":      userID,
		"total_zakat":  totalZakat,
		"history":      zakatHistory,
		"record_count": len(zakatHistory),
	})
}

// GetWalletBlockchainHistory returns blockchain history for a wallet
func (h *ReportsHandler) GetWalletBlockchainHistory(c *gin.Context) {
	walletID := c.Query("wallet_id")
	if walletID == "" {
		userID, _ := c.Get("userID")
		wallet, err := h.db.GetWalletByUserID(userID.(string))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
			return
		}
		walletID = wallet.WalletID
	}

	// Get all transaction logs for this wallet
	logs, err := h.db.GetTransactionLogs(walletID, "", 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transaction logs"})
		return
	}

	// Get UTXOs
	utxos, err := h.blockchainService.GetUTXOsForWallet(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get UTXOs"})
		return
	}

	balance := h.blockchainService.GetBalance(walletID)

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":    walletID,
		"balance":      balance,
		"utxos":        utxos,
		"transactions": logs,
		"transaction_count": len(logs),
		"utxo_count":   len(utxos),
	})
}

// GetBlockExplorer returns system-wide block explorer data
func (h *ReportsHandler) GetBlockExplorer(c *gin.Context) {
	// Get pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "50")
	
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}

	// Get all blocks
	blocks, err := h.blockchainService.GetAllBlocks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get blocks"})
		return
	}

	// Calculate pagination
	totalBlocks := len(blocks)
	start := (page - 1) * limit
	end := start + limit
	if end > totalBlocks {
		end = totalBlocks
	}

	var paginatedBlocks []*blockchain.Block
	if start < totalBlocks {
		paginatedBlocks = blocks[start:end]
	}

	// Calculate statistics
	totalTransactions := 0
	for _, block := range blocks {
		totalTransactions += len(block.Transactions)
	}

	latestBlock := h.blockchainService.GetLatestBlock()
	pendingTxs := h.blockchainService.GetPendingTransactions()

	c.JSON(http.StatusOK, gin.H{
		"blocks":            paginatedBlocks,
		"total_blocks":      totalBlocks,
		"total_transactions": totalTransactions,
		"latest_block":      latestBlock,
		"pending_transactions": len(pendingTxs),
		"is_valid":          h.blockchainService.ValidateBlockchain(),
		"page":              page,
		"limit":             limit,
		"has_more":          end < totalBlocks,
	})
}

// GetTransactionSummary returns total sent/received summary
func (h *ReportsHandler) GetTransactionSummary(c *gin.Context) {
	userID, _ := c.Get("userID")
	wallet, err := h.db.GetWalletByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	// Get all transaction logs
	logs, err := h.db.GetTransactionLogs(wallet.WalletID, "", 10000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transaction logs"})
		return
	}

	var sentTotal, receivedTotal, zakatTotal float64
	var sentCount, receivedCount, zakatCount int

	for _, log := range logs {
		switch log.TxType {
		case "sent":
			sentTotal += log.Amount
			sentCount++
		case "received":
			receivedTotal += log.Amount
			receivedCount++
		case "zakat_deduction":
			zakatTotal += log.Amount
			zakatCount++
		}
	}

	balance := h.blockchainService.GetBalance(wallet.WalletID)

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":      wallet.WalletID,
		"balance":        balance,
		"sent": gin.H{
			"total": sentTotal,
			"count": sentCount,
		},
		"received": gin.H{
			"total": receivedTotal,
			"count": receivedCount,
		},
		"zakat": gin.H{
			"total": zakatTotal,
			"count": zakatCount,
		},
	})
}

