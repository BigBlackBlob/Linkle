package main

import (
	"os"

	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
)

func main() {
	os.Exit(storesqlite.RunDBSnapshotCLI(os.Args[1:], os.Stderr))
}
