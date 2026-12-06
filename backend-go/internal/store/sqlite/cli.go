package sqlite

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"
)

// RunDBCheckCLI runs the offline database readiness check CLI and returns a process exit code.
func RunDBCheckCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("dbcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	databasePath := fs.String("db", "", "path to a SQLite database copy")
	busyTimeout := fs.Duration("busy-timeout", 5*time.Second, "SQLite busy timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *databasePath == "" {
		fmt.Fprintln(stderr, "-db is required")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	database, err := OpenImmutable(ctx, *databasePath, *busyTimeout, 1)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer database.Close()
	result, err := CheckRequired(ctx, database)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if !result.OK() {
		return 1
	}
	return 0
}

// RunDBSnapshotCLI runs the consistent SQLite snapshot CLI and returns a process exit code.
func RunDBSnapshotCLI(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("dbsnapshot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	source := fs.String("source", "", "path to the source SQLite database (opened read-only)")
	destination := fs.String("destination", "", "path for a new consistent SQLite snapshot")
	busyTimeout := fs.Duration("busy-timeout", 5*time.Second, "SQLite busy timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *source == "" || *destination == "" {
		fmt.Fprintln(stderr, "-source and -destination are required")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := SnapshotDatabase(ctx, *source, *destination, *busyTimeout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
