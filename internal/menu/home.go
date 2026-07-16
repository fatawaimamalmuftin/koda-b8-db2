package menu

import (
	"bufio"
	"fmt"
	"os"
)

func HomeMenu() {

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println()
		fmt.Println("===================================")
		fmt.Println("        E-WALLET CLI")
		fmt.Println("===================================")
		fmt.Println("1. Register")
		fmt.Println("2. Login")
		fmt.Println("0. Exit")
		fmt.Print("Pilih Menu : ")

		var pilih int

		fmt.Fscan(reader, &pilih)

		switch pilih {

		case 1:
			RegisterMenu()

		case 2:
			LoginMenu()

		case 0:
			fmt.Println("Terima kasih 👋")
			os.Exit(0)

		default:
			fmt.Println("Menu tidak tersedia")

		}

	}
}
