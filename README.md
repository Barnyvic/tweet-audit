# Tweet Audit

Analyse your X (Twitter) archive using Gemini AI and flag tweets for deletion based on custom criteria.

## Setup

1. **Get your Twitter Archive**:
   - Go to X Settings -> Your Account -> Download an archive of your data.
   - Wait for the email and download the zip file.

2. **Get a Gemini API Key**:
   - Visit [Google AI Studio](https://aistudio.google.com/).
   - Create an API key.

3. **Configuration**:
   - Copy `config.example.json` to `config.json`.
   - Edit `config.json`:
     - Set `gemini_api_key` to your key.
     - Set `archive_path` to the path of your downloaded zip file (e.g., `C:/Users/You/Downloads/twitter-archive.zip`).
     - Customize the `criteria` as needed.

## Usage

Run the tool:

```bash
go run cmd/tweet-audit/main.go
```

Or build and run:

```bash
go build -o tweet-audit.exe ./cmd/tweet-audit
./tweet-audit.exe
```

## Output

The tool will generate `audit_results.csv` with the following columns:
- `tweet_url`: Link to the tweet.
- `tweet_id`: ID of the tweet.
- `deleted`: `true` if flagged for deletion.
- `reason`: Why it was flagged.
- `confidence`: AI confidence score.

## Development

Run tests:

```bash
go test ./internal/...
```
