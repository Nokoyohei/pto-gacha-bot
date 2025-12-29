package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"time"

	"pandaTO-gacha-bot/internal/browser"
	"pandaTO-gacha-bot/internal/config"
	"pandaTO-gacha-bot/internal/db"
	"pandaTO-gacha-bot/internal/server"
)

//go:embed web/dist/*
var staticFiles embed.FS

func main() {
	// Command line flags
	credentialsFile := flag.String("credentials", "credentials", "Path to credentials file")
	dbFile := flag.String("db", "draw_results.db", "Path to SQLite database file")
	headless := flag.Bool("headless", false, "Run browser in headless mode")
	serverMode := flag.Bool("server", false, "Start web server to view results")
	port := flag.Int("port", 8080, "Web server port")
	flag.Parse()

	// Initialize database
	database, err := db.InitDB(*dbFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// Server mode
	if *serverMode {
		srv, err := server.New(database, staticFiles)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating server: %v\n", err)
			os.Exit(1)
		}
		if err := srv.Start(*port); err != nil {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Gacha bot mode
	fmt.Println("=== PandaTO Gacha Bot ===")
	fmt.Printf("Date: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	// Load credentials
	fmt.Println("Loading credentials...")
	credentials, err := config.LoadCredentials(*credentialsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading credentials: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Found %d account(s)\n\n", len(credentials))

	fmt.Println("Database ready")

	// Process each account
	successCount := 0
	skippedCount := 0
	failCount := 0

	for i, cred := range credentials {
		fmt.Printf("[%d/%d] Processing account: %s\n", i+1, len(credentials), cred.Username)

		// Create new browser instance for each account
		b, err := browser.NewBrowser(*headless)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Error creating browser: %v\n", err)
			failCount++
			continue
		}

		// Login
		err = b.Login(cred.Username, cred.Password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Error logging in: %v\n", err)
			b.Close()
			failCount++
			continue
		}

		// Execute draw
		result, alreadyDrawn, err := b.ExecuteDraw()
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Error executing draw: %v\n", err)
			b.Close()
			failCount++
			continue
		}

		// Display result
		fmt.Printf("  Result: %s\n", result)

		if alreadyDrawn {
			skippedCount++
		} else {
			// Save result to database only if new draw
			err = database.SaveResult(result, cred.Username)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  Error saving result: %v\n", err)
			} else {
				fmt.Println("  Saved to database")
			}
			successCount++
		}

		// Close browser
		b.Close()

		// Wait between accounts to avoid rate limiting
		if i < len(credentials)-1 {
			fmt.Println("  Waiting before next account...")
			time.Sleep(2 * time.Second)
		}
		fmt.Println()
	}

	// Summary
	fmt.Println("=== Summary ===")
	fmt.Printf("Total accounts: %d\n", len(credentials))
	fmt.Printf("Successful: %d\n", successCount)
	fmt.Printf("Skipped (already drawn): %d\n", skippedCount)
	fmt.Printf("Failed: %d\n", failCount)
}
