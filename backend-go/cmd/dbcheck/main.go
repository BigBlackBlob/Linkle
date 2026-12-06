package main

import (
	"os"

	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
)

func main() {
	os.Exit(storesqlite.RunDBCheckCLI(os.Args[1:], os.Stdout, os.Stderr))
}
