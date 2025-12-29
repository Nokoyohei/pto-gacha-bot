package browser

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

const (
	baseURL = "https://pandatrickster.com"
	drawURL = "https://pandatrickster.com/draw"
)

type Browser struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// NewBrowser creates a new browser instance
func NewBrowser(headless bool) (*Browser, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", headless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(1280, 800),
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)

	// Set overall timeout
	ctx, cancel = context.WithTimeout(ctx, 120*time.Second)

	return &Browser{
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

// Close closes the browser
func (b *Browser) Close() {
	b.cancel()
}

// Login performs login to the website
func (b *Browser) Login(username, password string) error {
	fmt.Printf("  Logging in as %s...\n", username)

	err := chromedp.Run(b.ctx,
		chromedp.Navigate(baseURL),
		chromedp.WaitVisible(`#loginToggle`, chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),

		// Click login toggle button to show form
		chromedp.Click(`#loginToggle`, chromedp.ByQuery),
		chromedp.Sleep(300*time.Millisecond),

		// Fill username
		chromedp.SendKeys(`input[name="login"]`, username, chromedp.ByQuery),
		// Fill password
		chromedp.SendKeys(`input[name="pass"]`, password, chromedp.ByQuery),

		// Click submit button
		chromedp.Click(`#loginForm input[type="submit"]`, chromedp.ByQuery),

		// Wait for response
		chromedp.Sleep(2*time.Second),
	)

	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	// Check for error modal
	var hasError bool
	chromedp.Run(b.ctx,
		chromedp.Evaluate(`document.querySelector('.swal2-icon-error') !== null`, &hasError),
	)

	if hasError {
		// Click OK to dismiss
		chromedp.Run(b.ctx,
			chromedp.Click(`.swal2-confirm`, chromedp.ByQuery),
		)
		return fmt.Errorf("invalid credentials")
	}

	fmt.Printf("  Login successful for %s\n", username)
	return nil
}

// ExecuteDraw navigates to draw page and clicks the daily draw button
func (b *Browser) ExecuteDraw() (string, bool, error) {
	fmt.Println("  Navigating to draw page...")

	var result string

	err := chromedp.Run(b.ctx,
		chromedp.Navigate(drawURL),
		chromedp.WaitVisible(`body`, chromedp.ByQuery),
		chromedp.Sleep(1*time.Second),
	)
	if err != nil {
		return "", false, fmt.Errorf("failed to navigate to draw page: %w", err)
	}

	// Check if already drawn (countdown timer visible)
	var clockVisible bool
	var remainingTime string
	chromedp.Run(b.ctx,
		chromedp.Evaluate(`document.querySelector('#clock') !== null`, &clockVisible),
	)
	if clockVisible {
		chromedp.Run(b.ctx,
			chromedp.Text(`#clock`, &remainingTime, chromedp.ByQuery),
		)
		return fmt.Sprintf("Already drawn (next: %s)", remainingTime), true, nil
	}

	// Click the daily draw button
	fmt.Println("  Clicking draw button...")
	err = chromedp.Run(b.ctx,
		chromedp.Click(`input.daily-button[type="submit"]`, chromedp.ByQuery),
	)
	if err != nil {
		return "", false, fmt.Errorf("could not click draw button: %w", err)
	}

	// Wait for SweetAlert2 modal to appear
	err = chromedp.Run(b.ctx,
		chromedp.WaitVisible(`#swal2-html-container`, chromedp.ByQuery),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Text(`#swal2-html-container`, &result, chromedp.ByQuery),
	)

	if err != nil || result == "" {
		result = "Draw completed (result text not captured)"
	} else {
		result = parseDrawResult(result)
	}

	return result, false, nil
}

// parseDrawResult extracts the item name from the full result text
func parseDrawResult(text string) string {
	// Pattern: "Congratulations! You got:\n\nItem Name\n\nPlease come back..."
	re := regexp.MustCompile(`You got:\s*(.+?)\s*Please come back`)
	matches := re.FindStringSubmatch(text)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return strings.TrimSpace(text)
}

// CheckAlreadyDrawn checks if the user has already drawn today
func (b *Browser) CheckAlreadyDrawn() (bool, error) {
	var buttonDisabled bool
	var alreadyDrawnText string

	// Check for disabled button or "already drawn" message
	chromedp.Run(b.ctx,
		chromedp.Evaluate(`document.querySelector('button:disabled, .already-drawn, .drawn-today') !== null`, &buttonDisabled),
	)

	chromedp.Run(b.ctx,
		chromedp.Text(`.already-drawn, .drawn-today, [class*="already"]`, &alreadyDrawnText, chromedp.ByQuery),
	)

	return buttonDisabled || alreadyDrawnText != "", nil
}
