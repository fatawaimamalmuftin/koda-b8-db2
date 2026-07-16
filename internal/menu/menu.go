package menu

import (
	"bufio"
	"fmt"
	"os"

	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/user"
)

func RegisterMenu() {

	reader := bufio.NewReader(os.Stdin)

	var u user.User

	fmt.Print("Nama : ")
	u.FullName, _ = reader.ReadString('\n')

	fmt.Print("Username : ")
	u.Username, _ = reader.ReadString('\n')

	fmt.Print("Email : ")
	u.Email, _ = reader.ReadString('\n')

	fmt.Print("Password : ")
	u.PasswordHash, _ = reader.ReadString('\n')

	err := user.Register(u)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Register Success")
}
