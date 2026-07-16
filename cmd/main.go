package main

import (
	"os"
	"os/exec"

	"github.com/fatawaimamalmuftin/koda-b8-db2/config"
	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/menu"
)

func Clear() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func main() {
	config.ConnectDB()
	// menu.RegisterMenu()
	// menu.LoginMenu()
	menu.HomeMenu()
}
