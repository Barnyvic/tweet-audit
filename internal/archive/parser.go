package archive

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Barnyvic/tweet-audit/internal/models"
)

type Parser struct {
	archivePath string
}

func NewParser(archivePath string) *Parser {
	return &Parser{
		archivePath: archivePath,
	}
}

func (p *Parser) Parse() ([]models.Tweet, error) {
	info, err := os.Stat(p.archivePath)
	if err != nil {
		return nil, fmt.Errorf("failed to access archive path: %w", err)
	}

	if info.IsDir() {
		return p.parseDirectory(p.archivePath)
	}

	return p.parseZip(p.archivePath)
}

func (p *Parser) parseZip(zipPath string) ([]models.Tweet, error) {
	zipFile, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open zip file: %w", err)
	}
	defer zipFile.Close()

	var tweetsFile *zip.File

	for _, file := range zipFile.File {
		if strings.HasSuffix(file.Name, "tweets.js") || strings.HasSuffix(file.Name, "tweets.json") {
			tweetsFile = file
			break
		}
	}

	if tweetsFile == nil {
		return nil, fmt.Errorf("tweets.js or tweets.json not found in zip")
	}

	reader, err := tweetsFile.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open tweets file inside zip: %w", err)
	}
	defer reader.Close()

	return p.decodeTweets(reader, tweetsFile.Name)
}

func (p *Parser) parseDirectory(dirPath string) ([]models.Tweet, error) {
	matches, err := filepath.Glob(filepath.Join(dirPath, "*tweets.js"))
	if err == nil && len(matches) > 0 {
		return p.parseFile(matches[0])
	}
	
	matches, err = filepath.Glob(filepath.Join(dirPath, "*tweets.json"))
	if err == nil && len(matches) > 0 {
		return p.parseFile(matches[0])
	}

	matches, err = filepath.Glob(filepath.Join(dirPath, "data", "*tweets.js"))
	if err == nil && len(matches) > 0 {
		return p.parseFile(matches[0])
	}

	return nil, fmt.Errorf("tweets file not found in directory")
}

func (p *Parser) parseFile(filePath string) ([]models.Tweet, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return p.decodeTweets(f, filePath)
}

func (p *Parser) decodeTweets(r io.Reader, filename string) ([]models.Tweet, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	if strings.HasSuffix(filename, ".js") {
		index := bytes.IndexByte(content, '[')
		if index != -1 {
			content = content[index:]
		}
	}

	var wrappers []models.TweetWrapper
	if err := json.Unmarshal(content, &wrappers); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tweets: %w", err)
	}

	tweets := make([]models.Tweet, len(wrappers))
	for i, w := range wrappers {
		tweets[i] = w.Tweet
	}

	return tweets, nil
}