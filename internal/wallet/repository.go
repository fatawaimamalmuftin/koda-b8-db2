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

func GetWalletByUserID(userID int) (WalletInfo, error) {

	var wallet WalletInfo

	query := `
	SELECT
		users.full_name,
		wallets.wallet_number,
		wallets.balance
	FROM users
	JOIN wallets
	ON users.id = wallets.user_id
	WHERE users.id = $1
	`

	err := config.DB.QueryRow(query, userID).Scan(
		&wallet.FullName,
		&wallet.WalletNumber,
		&wallet.Balance,
	)

	return wallet, err
}
