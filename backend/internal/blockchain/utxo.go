package blockchain

// UTXO represents an Unspent Transaction Output
type UTXO struct {
	ID        string  `json:"id"`
	TxID      string  `json:"tx_id"`
	OutputIdx int     `json:"output_idx"`
	WalletID  string  `json:"wallet_id"`
	Amount    float64 `json:"amount"`
	Spent     bool    `json:"spent"`
}

// MarkAsSpent marks the UTXO as spent
func (u *UTXO) MarkAsSpent() {
	u.Spent = true
}

// IsSpent returns whether the UTXO is spent
func (u *UTXO) IsSpent() bool {
	return u.Spent
}

