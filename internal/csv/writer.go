package csv

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/Barnyvic/tweet-audit/internal/models"
)

type Writer struct {
	path string
}

func NewWriter(path string) *Writer {
	return &Writer{path: path}
}

func (w *Writer) Write(results []models.EvaluateResult) error {
	file, err := os.Create(w.path)
	if err != nil {
		return fmt.Errorf("failed to create csv file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"tweet_url", "tweet_id", "deleted", "reason", "confidence"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	for _, res := range results {
		record := []string{
			res.TweetURL,
			res.TweetID,
			strconv.FormatBool(res.Flagged),
			res.Reason,
			fmt.Sprintf("%.2f", res.Confidence),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}
