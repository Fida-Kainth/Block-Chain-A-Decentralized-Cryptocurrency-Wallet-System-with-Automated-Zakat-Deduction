package handlers

import (
	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BlockchainHandler struct {
	blockchainService *blockchain.Service
	db                database.Database
}

func NewBlockchainHandler(bcService *blockchain.Service, db database.Database) *BlockchainHandler {
	return &BlockchainHandler{
		blockchainService: bcService,
		db:                db,
	}
}

// GetBlockchain returns the blockchain status
func (h *BlockchainHandler) GetBlockchain(c *gin.Context) {
	latestBlock := h.blockchainService.GetLatestBlock()
	pendingTxs := h.blockchainService.GetPendingTransactions()

	c.JSON(http.StatusOK, gin.H{
		"chain_length":    len(h.blockchainService.GetBlockchain().Chain),
		"latest_block":    latestBlock,
		"pending_txs":     len(pendingTxs),
		"is_valid":        h.blockchainService.ValidateBlockchain(),
		"difficulty":      h.blockchainService.GetBlockchain().Difficulty,
		"mining_reward":   h.blockchainService.GetBlockchain().MiningReward,
	})
}

// GetBlock returns a block by index
func (h *BlockchainHandler) GetBlock(c *gin.Context) {
	var uri struct {
		Index int64 `uri:"index" binding:"required"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid block index"})
		return
	}

	block, err := h.blockchainService.GetBlockByIndex(uri.Index)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Block not found"})
		return
	}

	c.JSON(http.StatusOK, block)
}

// GetAllBlocks returns all blocks
func (h *BlockchainHandler) GetAllBlocks(c *gin.Context) {
	blocks, err := h.blockchainService.GetAllBlocks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get blocks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"blocks": blocks,
		"count":  len(blocks),
	})
}

// GetPendingTransactions returns pending transactions
func (h *BlockchainHandler) GetPendingTransactions(c *gin.Context) {
	pendingTxs := h.blockchainService.GetPendingTransactions()
	c.JSON(http.StatusOK, gin.H{
		"transactions": pendingTxs,
		"count":        len(pendingTxs),
	})
}

// CreateTransaction creates a new transaction
func (h *BlockchainHandler) CreateTransaction(c *gin.Context) {
	var req struct {
		FromWalletID string                  `json:"from_wallet_id" binding:"required"`
		PrivateKey   string                  `json:"private_key" binding:"required"`
		Inputs       []*blockchain.TxInput    `json:"inputs" binding:"required"`
		Outputs      []*blockchain.TxOutput  `json:"outputs" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user's wallet to verify ownership
	userID, _ := c.Get("userID")
	wallet, err := h.db.GetWalletByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	if wallet.WalletID != req.FromWalletID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Wallet ID mismatch"})
		return
	}

	// Validate wallet ID
	if !blockchain.ValidateWalletID(req.FromWalletID) {
		// Log invalid wallet ID
		ipAddress := c.ClientIP()
		// TODO: Add system logger here
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid wallet ID"})
		return
	}

	// Create and sign transaction
	tx, err := h.blockchainService.CreateTransaction(
		req.FromWalletID,
		req.PrivateKey,
		req.Inputs,
		req.Outputs,
	)
	if err != nil {
		// Log signature failure or other errors
		ipAddress := c.ClientIP()
		// TODO: Add system logger here
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify signature
	// TODO: Get public key and verify
	if !tx.Verify(wallet.PublicKey) {
		ipAddress := c.ClientIP()
		// TODO: Log signature failure
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction signature"})
		return
	}

	// Add to pending pool
	if err := h.blockchainService.AddTransaction(tx); err != nil {
		// Log rejected transaction
		ipAddress := c.ClientIP()
		// TODO: Add system logger here
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log sent transaction
	// TODO: Add transaction logger here

	c.JSON(http.StatusOK, gin.H{
		"transaction": tx,
		"message":     "Transaction added to pending pool",
	})
}

// MineBlock mines pending transactions
func (h *BlockchainHandler) MineBlock(c *gin.Context) {
	userID, _ := c.Get("userID")
	wallet, err := h.db.GetWalletByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	block, err := h.blockchainService.MinePendingTransactions(wallet.WalletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Log mining event
	// TODO: Add system logger here to log mining event

	// Log mined transactions
	// TODO: Add transaction logger here for each transaction

	c.JSON(http.StatusOK, gin.H{
		"block":    block,
		"message":  "Block mined successfully",
	})
}

// GetBalance returns balance for a wallet
func (h *BlockchainHandler) GetBalance(c *gin.Context) {
	walletID := c.Query("wallet_id")
	if walletID == "" {
		// Get user's wallet
		userID, _ := c.Get("userID")
		wallet, err := h.db.GetWalletByUserID(userID.(string))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
			return
		}
		walletID = wallet.WalletID
	}

	balance := h.blockchainService.GetBalance(walletID)
	utxos, err := h.blockchainService.GetUTXOsForWallet(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get UTXOs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id": walletID,
		"balance":   balance,
		"utxos":     utxos,
		"utxo_count": len(utxos),
	})
}

// GetUTXOs returns UTXOs for a wallet
func (h *BlockchainHandler) GetUTXOs(c *gin.Context) {
	walletID := c.Query("wallet_id")
	if walletID == "" {
		// Get user's wallet
		userID, _ := c.Get("userID")
		wallet, err := h.db.GetWalletByUserID(userID.(string))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
			return
		}
		walletID = wallet.WalletID
	}

	utxos, err := h.blockchainService.GetUTXOsForWallet(walletID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get UTXOs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id": walletID,
		"utxos":     utxos,
		"count":     len(utxos),
	})
}

// RevalidateUTXOs revalidates all UTXOs
func (h *BlockchainHandler) RevalidateUTXOs(c *gin.Context) {
	if err := h.blockchainService.RevalidateUTXOs(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "UTXOs revalidated successfully",
	})
}

