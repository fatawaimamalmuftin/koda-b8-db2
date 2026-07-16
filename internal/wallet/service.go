package wallet

import "fmt"

func GenerateWalletNumber(id int) string {

	return fmt.Sprintf("WLT%06d", id)

}

func ShowBalance(userID int) (WalletInfo, error) {
	return GetWalletByUserID(userID)
}
