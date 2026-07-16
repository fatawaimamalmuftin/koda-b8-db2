package main

import (
	"github.com/fatawaimamalmuftin/koda-b8-db2/config"
	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/menu"
)

func main() {
	config.ConnectDB()
	menu.RegisterMenu()
}
