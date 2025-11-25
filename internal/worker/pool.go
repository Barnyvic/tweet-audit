package worker

import (
	"context"
	"fmt"
	"sync"

	"github.com/Barnyvic/tweet-audit/internal/analysis"
	"github.com/Barnyvic/tweet-audit/internal/config"
	"github.com/Barnyvic/tweet-audit/internal/models"
	"golang.org/x/time/rate"
)

type Pool struct {
	analyzer *analysis.Analyzer
	cfg      config.Config
	workers  int
	limiter  *rate.Limiter
}

func NewPool(analyzer *analysis.Analyzer, cfg config.Config, workers int, rpm int) *Pool {
	return &Pool{
		analyzer: analyzer,
		cfg:      cfg,
		workers:  workers,
		limiter:  rate.NewLimiter(rate.Limit(float64(rpm)/60.0), 1), 
	}
}

func (p *Pool) Run(ctx context.Context, tweets []models.Tweet) <-chan models.EvaluateResult {
	results := make(chan models.EvaluateResult, len(tweets))
	jobs := make(chan models.Tweet, len(tweets))

	for _, t := range tweets {
		jobs <- t
	}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(p.workers)

	for i := 0; i < p.workers; i++ {
		go func() {
			defer wg.Done()
			for tweet := range jobs {
				if err := p.limiter.Wait(ctx); err != nil {
					return 
				}

				res, err := p.analyzer.Analyze(ctx, tweet, p.cfg.Criteria)
				if err != nil {
					fmt.Printf("Error analyzing tweet %s: %v\n", tweet.ID, err)
					fmt.Printf("Error analyzing tweet %s: %v\n", tweet.ID, err)
					continue
				}

				results <- res
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
