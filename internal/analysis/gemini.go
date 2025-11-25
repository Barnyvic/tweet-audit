package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Barnyvic/tweet-audit/internal/config"
	"github.com/Barnyvic/tweet-audit/internal/models"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type Analyzer struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

func NewAnalyzer(ctx context.Context, apiKey string) (*Analyzer, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	model := client.GenerativeModel("gemini-1.5-flash") 
	model.SetTemperature(0.1) 
	model.ResponseMIMEType = "application/json"

	return &Analyzer{
		client: client,
		model:  model,
	}, nil
}

func (a *Analyzer) Close() {
	a.client.Close()
}

func (a *Analyzer) Analyze(ctx context.Context, tweet models.Tweet, criteria config.Criteria) (models.EvaluateResult, error) {
	prompt := a.buildPrompt(tweet, criteria)

	resp, err := a.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return models.EvaluateResult{}, fmt.Errorf("gemini api error: %w", err)
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return models.EvaluateResult{}, fmt.Errorf("no response from gemini")
	}

	var result struct {
		Flagged    bool    `json:"flagged"`
		Reason     string  `json:"reason"`
		Confidence float64 `json:"confidence"`
	}

	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			cleanTxt := strings.TrimPrefix(string(txt), "```json")
			cleanTxt = strings.TrimSuffix(cleanTxt, "```")
			cleanTxt = strings.TrimSpace(cleanTxt)

			if err := json.Unmarshal([]byte(cleanTxt), &result); err != nil {
				return models.EvaluateResult{}, fmt.Errorf("failed to parse json response: %w, text: %s", err, string(txt))
			}
			break
		}
	}

	return models.EvaluateResult{
		TweetID:    tweet.ID,
		TweetURL:   fmt.Sprintf("https://x.com/i/status/%s", tweet.ID),
		Flagged:    result.Flagged,
		Reason:     result.Reason,
		Confidence: result.Confidence,
	}, nil
}

func (a *Analyzer) buildPrompt(tweet models.Tweet, criteria config.Criteria) string {
	criteriaJSON, _ := json.Marshal(criteria)
	
	return fmt.Sprintf(`
You are a personal brand reputation manager. Evaluate the following tweet against the user's alignment criteria.

Tweet Content: "%s"
Date: %s

Alignment Criteria:
%s

Task:
Determine if this tweet should be deleted based on the criteria.
Return a JSON object with:
- "flagged": boolean (true if it violates criteria and should be deleted)
- "reason": string (brief explanation)
- "confidence": number (0.0 to 1.0)

Output JSON only.
`, tweet.FullText, tweet.CreatedAt, string(criteriaJSON))
}
