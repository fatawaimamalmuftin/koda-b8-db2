package menu

import (
	"bufio"
	"fmt"
	"os"

	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/session"
)

func Dashboard() {

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println()
		fmt.Println("===================================")
		fmt.Printf("Selamat Datang %s\n", session.Current.Username)
		fmt.Println("===================================")
		fmt.Println("1. Show Balance")
		fmt.Println("2. Transfer")
		fmt.Println("3. List Users")
		fmt.Println("4. Transfer History")
		fmt.Println("5. Logout")
		fmt.Println("0. Exit")
		fmt.Print("Pilih Menu : ")

		var pilih int

		fmt.Fscan(reader, &pilih)

		switch pilih {

		case 1:
			fmt.Println("Show Balance")

		case 2:
			fmt.Println("Transfer")

		case 3:
			fmt.Println("List Users")

		case 4:
			fmt.Println("Transfer History")

		case 5:
			session.Current = session.Session{}
			fmt.Println("Logout Berhasil")
			return

		case 0:
			os.Exit(0)

		default:
			fmt.Println("Menu Tidak Tersedia")

		}

	}
}
