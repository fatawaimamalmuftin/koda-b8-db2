package menu

import (
	"bufio"
	"fmt"
	"os"
	"strings"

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

	u.FullName = strings.TrimSpace(u.FullName)
	u.Username = strings.TrimSpace(u.Username)
	u.Email = strings.TrimSpace(u.Email)
	u.PasswordHash = strings.TrimSpace(u.PasswordHash)

	err := user.Register(u)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("===================================")
	fmt.Println("✅ Register Success")
	fmt.Println("===================================")
}