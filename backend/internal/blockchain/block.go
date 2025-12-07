package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// Block represents a block in the blockchain
type Block struct {
	Index        int64         `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []*Transaction `json:"transactions"`
	PrevHash     string        `json:"prev_hash"`
	Nonce        int64         `json:"nonce"`
	Hash         string        `json:"hash"`
	MerkleRoot   string        `json:"merkle_root"`
}

// NewBlock creates a new block
func NewBlock(index int64, transactions []*Transaction, prevHash string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Unix(),
		Transactions: transactions,
		PrevHash:     prevHash,
		Nonce:        0,
	}

	// Calculate merkle root
	block.MerkleRoot = block.calculateMerkleRoot()

	return block
}

// CalculateHash calculates the hash of the block
func (b *Block) CalculateHash() string {
	data := struct {
		Index        int64          `json:"index"`
		Timestamp    int64          `json:"timestamp"`
		Transactions []*Transaction `json:"transactions"`
		PrevHash     string         `json:"prev_hash"`
		Nonce        int64          `json:"nonce"`
		MerkleRoot   string         `json:"merkle_root"`
	}{
		Index:        b.Index,
		Timestamp:    b.Timestamp,
		Transactions: b.Transactions,
		PrevHash:     b.PrevHash,
		Nonce:        b.Nonce,
		MerkleRoot:   b.MerkleRoot,
	}

	jsonData, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

// calculateMerkleRoot calculates the merkle root of transactions
func (b *Block) calculateMerkleRoot() string {
	if len(b.Transactions) == 0 {
		return ""
	}

	if len(b.Transactions) == 1 {
		return b.Transactions[0].ID
	}

	// Simple merkle tree implementation
	hashes := make([]string, len(b.Transactions))
	for i, tx := range b.Transactions {
		hashes[i] = tx.ID
	}

	for len(hashes) > 1 {
		var nextLevel []string
		for i := 0; i < len(hashes); i += 2 {
			if i+1 < len(hashes) {
				combined := hashes[i] + hashes[i+1]
				hash := sha256.Sum256([]byte(combined))
				nextLevel = append(nextLevel, hex.EncodeToString(hash[:]))
			} else {
				nextLevel = append(nextLevel, hashes[i])
			}
		}
		hashes = nextLevel
	}

	return hashes[0]
}

// Mine performs proof-of-work mining
func (b *Block) Mine(difficulty int) {
	target := ""
	for i := 0; i < difficulty; i++ {
		target += "0"
	}

	for {
		b.Hash = b.CalculateHash()
		if len(b.Hash) >= difficulty && b.Hash[:difficulty] == target {
			break
		}
		b.Nonce++
	}
}

// IsValid validates the block structure and hash
func (b *Block) IsValid(prevBlock *Block, difficulty int) bool {
	// Validate index
	if prevBlock != nil && b.Index != prevBlock.Index+1 {
		return false
	}

	// Validate previous hash
	if prevBlock != nil && b.PrevHash != prevBlock.Hash {
		return false
	}

	// Validate hash
	calculatedHash := b.CalculateHash()
	if b.Hash != calculatedHash {
		return false
	}

	// Validate proof-of-work
	target := ""
	for i := 0; i < difficulty; i++ {
		target += "0"
	}
	if len(b.Hash) < difficulty || b.Hash[:difficulty] != target {
		return false
	}

	// Validate merkle root
	calculatedMerkleRoot := b.calculateMerkleRoot()
	if b.MerkleRoot != calculatedMerkleRoot {
		return false
	}

	return true
}

