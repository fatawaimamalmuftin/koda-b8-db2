package wallet

import "fmt"

func GenerateWalletNumber(id int) string {

	return fmt.Sprintf("WLT%06d", id)

}