package wallet

import "time"

type Wallet struct {
	ID           int
	WalletNumber string
	UserID       int
	Balance      float64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type WalletInfo struct {
	FullName     string
	WalletNumber string
	Balance      float64
}
