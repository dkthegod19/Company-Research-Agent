package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"company-researcher/backend/utils/browserfetch"
)

func main() {
	f := browserfetch.NewChromeFetcher()
	defer f.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	text, err := f.FetchText(ctx, "https://example.com")
	if err != nil {
		log.Fatalf("fetch failed: %v", err)
	}
	fmt.Printf("got %d chars\n---\n%s\n", len(text), text)
}
