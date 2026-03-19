package lib

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	proxier "golang.org/x/net/proxy"
)

type addWordPayload struct {
	Language    string `json:"language"`
	Word        string `json:"word"`
	Star        int    `json:"star,omitempty"`
	ContextLine string `json:"context_line,omitempty"`
	CategoryIds []int  `json:"category_ids,omitempty"`
}

type addWordResponse struct {
	Message string `json:"message"`
}

func (this QueryParam) AddWordToStudyList(ret DictResult) {
	if this.IsSentence || strings.TrimSpace(this.WordString) == "" {
		return
	}

	token := strings.TrimSpace(os.Getenv("FRDIC_TOKEN"))
	if token == "" {
		return
	}

	language := strings.TrimSpace(os.Getenv("FRDIC_LANGUAGE"))
	if language == "" {
		language = "en"
	}

	categoryIds := parseCategoryIds(os.Getenv("FRDIC_CATEGORY_IDS"))

	contextLine := ""
	if len(ret.Sentences) > 0 && len(ret.Sentences[0]) > 0 {
		contextLine = strings.TrimSpace(ret.Sentences[0][0])
	}

	payload := addWordPayload{
		Language:    language,
		Word:        this.WordString,
		ContextLine: contextLine,
		CategoryIds: categoryIds,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		color.Red("AddWordToStudyList failed: %s", err.Error())
		return
	}

	client, err := newStudylistHTTPClient()
	if err != nil {
		color.Red("AddWordToStudyList failed: %s", err.Error())
		return
	}

	url := "https://api.frdic.com/api/open/v1/studylist/word"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		color.Red("AddWordToStudyList failed: %s", err.Error())
		return
	}

	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", buildAuthorization(token))

	resp, err := client.Do(req)
	if err != nil {
		color.Red("AddWordToStudyList failed: %s", err.Error())
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		color.Red("AddWordToStudyList failed: %s", resp.Status)
		return
	}

	var result addWordResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err == nil && result.Message != "" {
		color.Blue("    %s", result.Message)
	}
}

func buildAuthorization(token string) string {
	if strings.HasPrefix(strings.ToUpper(token), "NIS ") {
		return token
	}
	return fmt.Sprintf("NIS %s", token)
}

func parseCategoryIds(raw string) []int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int, 0, len(parts))
	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if v, err := strconv.Atoi(p); err == nil {
			ids = append(ids, v)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return ids
}

func newStudylistHTTPClient() (*http.Client, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	if proxy == "" {
		return client, nil
	}

	dialer, err := proxier.SOCKS5("tcp", proxy, nil, proxier.Direct)
	if err != nil {
		return nil, err
	}

	httpTransport := &http.Transport{}
	httpTransport.Dial = dialer.Dial
	client.Transport = httpTransport

	return client, nil
}
