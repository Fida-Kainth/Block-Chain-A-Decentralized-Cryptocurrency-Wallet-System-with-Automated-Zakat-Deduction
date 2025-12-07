package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetProfile retrieves user profile
func GetProfile(c *gin.Context) {
	// TODO: Implement profile retrieval
	// - Get userID from context (set by auth middleware)
	// - Fetch user from database
	// - Return profile data (name, email, CNIC, wallet ID)
	c.JSON(http.StatusOK, gin.H{"message": "Get profile endpoint - to be implemented"})
}

// UpdateProfile updates user profile
func UpdateProfile(c *gin.Context) {
	// TODO: Implement profile update
	// - Validate input (name, CNIC)
	// - If email changed, require re-verification
	// - Update database
	// - Return updated profile
	c.JSON(http.StatusOK, gin.H{"message": "Update profile endpoint - to be implemented"})
}

