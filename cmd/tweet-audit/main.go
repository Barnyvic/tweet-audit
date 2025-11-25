package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/Barnyvic/tweet-audit/internal/analysis"
	"github.com/Barnyvic/tweet-audit/internal/archive"
	"github.com/Barnyvic/tweet-audit/internal/config"
	"github.com/Barnyvic/tweet-audit/internal/csv"
	"github.com/Barnyvic/tweet-audit/internal/models"
	"github.com/Barnyvic/tweet-audit/internal/worker"
)

func main() {
	configPath := flag.String("config", "config.json", "Path to configuration file")
	outputPath := flag.String("output", "audit_results.csv", "Path to output CSV file")
	workers := flag.Int("workers", 5, "Number of concurrent workers")
	rpm := flag.Int("rpm", 10, "Requests per minute limit for Gemini API")
	flag.Parse()

	fmt.Println("Loading configuration...")
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	fmt.Printf("Parsing archive at %s...\n", cfg.ArchivePath)
	parser := archive.NewParser(cfg.ArchivePath)
	tweets, err := parser.Parse()
	if err != nil {
		log.Fatalf("Error parsing archive: %v", err)
	}
	fmt.Printf("Found %d tweets.\n", len(tweets))

	if len(tweets) == 0 {
		fmt.Println("No tweets found to analyze.")
		return
	}

	ctx := context.Background()
	analyzer, err := analysis.NewAnalyzer(ctx, cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Error creating analyzer: %v", err)
	}
	defer analyzer.Close()

	fmt.Println("Starting analysis...")
	pool := worker.NewPool(analyzer, *cfg, *workers, *rpm)
	
	startTime := time.Now()
	resultsChan := pool.Run(ctx, tweets)

	var results []models.EvaluateResult
	count := 0
	for res := range resultsChan {
		results = append(results, res)
		count++
		if count%10 == 0 {
			fmt.Printf("Processed %d/%d tweets...\n", count, len(tweets))
		}
	}
	
	duration := time.Since(startTime)
	fmt.Printf("Analysis complete in %v.\n", duration)

	fmt.Printf("Writing results to %s...\n", *outputPath)
	writer := csv.NewWriter(*outputPath)
	if err := writer.Write(results); err != nil {
		log.Fatalf("Error writing CSV: %v", err)
	}

	fmt.Println("Done!")
}
