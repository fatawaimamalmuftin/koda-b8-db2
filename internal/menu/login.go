package menu

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/user"
)

func LoginMenu() {

	reader := bufio.NewReader(os.Stdin)

	var username string
	var password string

	fmt.Print("Username : ")
	username, _ = reader.ReadString('\n')

	fmt.Print("Password : ")
	password, _ = reader.ReadString('\n')

	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	err := user.Login(username, password)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println()
	fmt.Println("===================================")
	fmt.Println("✅ Login Success")
	fmt.Println("===================================")

	Dashboard()
}
