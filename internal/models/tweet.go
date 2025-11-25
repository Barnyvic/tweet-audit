package models

type TweetWrapper struct {
	Tweet Tweet `json:"tweet"`
}

type Tweet struct {
	ID            string `json:"id"`
	IDStr         string `json:"id_str"`
	CreatedAt     string `json:"created_at"`
	FullText      string `json:"full_text"`
	RetweetCount  string `json:"retweet_count"` 
	FavoriteCount string `json:"favorite_count"`
	IsRetweet     bool   `json:"is_retweet,omitempty"` 
	Lang          string `json:"lang"`
}

type EvaluateResult struct {
	TweetURL   string  `json:"tweet_url"`
	TweetID    string  `json:"tweet_id"`
	Flagged    bool    `json:"flagged"`
	Reason     string  `json:"reason"`
	Confidence float64 `json:"confidence"`
}