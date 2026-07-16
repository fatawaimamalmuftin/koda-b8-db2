package wallet

import "github.com/fatawaimamalmuftin/koda-b8-db2/config"

func Create(wallet Wallet) error {

	query := `
	INSERT INTO wallets
	(
		wallet_number,
		user_id,
		balance
	)
	VALUES
	($1,$2,$3)
	`

	_, err := config.DB.Exec(
		query,
		wallet.WalletNumber,
		wallet.UserID,
		wallet.Balance,
	)

	return err
}