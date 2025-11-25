package archive

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestParser_ParseZip(t *testing.T) {
	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	// Create tweets.js
	f, err := zipWriter.Create("data/tweets.js")
	if err != nil {
		t.Fatal(err)
	}
	
	content := `window.YTD.tweet.part0 = [
		{
			"tweet": {
				"id": "123",
				"full_text": "Hello world",
				"created_at": "Wed Oct 10 20:19:24 +0000 2018"
			}
		}
	]`
	_, err = f.Write([]byte(content))
	if err != nil {
		t.Fatal(err)
	}

	zipWriter.Close()

	}

func TestDecodeTweets(t *testing.T) {
	
	p := &Parser{}
	jsContent := `window.YTD.tweet.part0 = [{"tweet": {"id": "1", "full_text": "test"}}]`
	reader := bytes.NewReader([]byte(jsContent))
	tweets, err := p.decodeTweets(reader, "tweets.js")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(tweets) != 1 {
		t.Fatalf("Expected 1 tweet, got %d", len(tweets))
	}
	if tweets[0].FullText != "test" {
		t.Errorf("Expected 'test', got '%s'", tweets[0].FullText)
	}

	jsonContent := `[{"tweet": {"id": "2", "full_text": "json test"}}]`
	reader = bytes.NewReader([]byte(jsonContent))
	tweets, err = p.decodeTweets(reader, "tweets.json")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(tweets) != 1 {
		t.Fatalf("Expected 1 tweet, got %d", len(tweets))
	}
	if tweets[0].FullText != "json test" {
		t.Errorf("Expected 'json test', got '%s'", tweets[0].FullText)
	}
}
