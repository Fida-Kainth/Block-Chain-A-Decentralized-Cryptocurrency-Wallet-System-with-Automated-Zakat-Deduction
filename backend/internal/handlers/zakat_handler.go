package handlers

import (
	"blockchain-zakat-backend/internal/blockchain"
	"blockchain-zakat-backend/internal/database"
	"blockchain-zakat-backend/internal/zakat"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ZakatHandler struct {
	blockchainService *blockchain.Service
	zakatScheduler    *zakat.Scheduler
	db                database.Database
}

func NewZakatHandler(bcService *blockchain.Service, scheduler *zakat.Scheduler, db database.Database) *ZakatHandler {
	return &ZakatHandler{
		blockchainService: bcService,
		zakatScheduler:    scheduler,
		db:                db,
	}
}

// ProcessZakat manually triggers Zakat processing for a wallet
func (h *ZakatHandler) ProcessZakat(c *gin.Context) {
	userID, _ := c.Get("userID")
	wallet, err := h.db.GetWalletByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	if err := h.zakatScheduler.ProcessZakatForWallet(wallet.WalletID, userID.(string)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Zakat processed successfully",
		"wallet_id": wallet.WalletID,
	})
}

// GetZakatEligibility checks if wallet is eligible for Zakat
func (h *ZakatHandler) GetZakatEligibility(c *gin.Context) {
	userID, _ := c.Get("userID")
	wallet, err := h.db.GetWalletByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	balance := h.blockchainService.GetBalance(wallet.WalletID)
	eligible := zakat.IsEligible(balance)
	zakatAmount := zakat.CalculateZakat(balance)
	nisab := zakat.GetNisabThreshold()

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":    wallet.WalletID,
		"balance":      balance,
		"eligible":     eligible,
		"zakat_amount": zakatAmount,
		"nisab":        nisab,
		"zakat_rate":   zakat.GetZakatRate(),
	})
}

