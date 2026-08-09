// Package browserfetch renders a URL in a real (headless) browser and
// extracts its visible text — for pages that need JS execution to show
// their content (e.g. some Glassdoor/Blind pages), which a plain HTTP
// fetch or search-snippet can miss.
package browserfetch

import (
	"context"
	"fmt"
	"strings"

	"github.com/chromedp/chromedp"
)

const maxTextLength = 8000 // keep deep-fetched pages from blowing up LLM context

type Fetcher interface {
	FetchText(ctx context.Context, url string) (string, error)
}

// ChromeFetcher drives headless Chrome via chromedp. It reuses one
// browser allocator across calls rather than launching a fresh Chrome
// process per fetch.
type ChromeFetcher struct {
	allocCtx context.Context
	cancel   context.CancelFunc
}

func NewChromeFetcher() *ChromeFetcher {
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), chromedp.DefaultExecAllocatorOptions[:]...)
	return &ChromeFetcher{allocCtx: allocCtx, cancel: cancel}
}

func (f *ChromeFetcher) Close() {
	f.cancel()
}

func (f *ChromeFetcher) FetchText(ctx context.Context, url string) (string, error) {
	tabCtx, cancel := chromedp.NewContext(f.allocCtx)
	defer cancel()

	var text string
	err := chromedp.Run(tabCtx,
		chromedp.Navigate(url),
		chromedp.Sleep(0), // navigation + chromedp's default load-event wait is usually enough for text-forward pages
		chromedp.Text("body", &text, chromedp.NodeVisible, chromedp.ByQuery),
	)
	if err != nil {
		return "", fmt.Errorf("rendering %s: %w", url, err)
	}

	text = strings.TrimSpace(text)
	if len(text) > maxTextLength {
		text = text[:maxTextLength]
	}
	return text, nil
}
