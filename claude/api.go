package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model     string    `json:"model"`
	MaxTokens uint      `json:"max_tokens"`
	Messages  []Message `json:"messages"`
}

type ResponseContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ResponseBody struct {
	Model   string            `json:"model"`
	Type    string            `json:"type"`
	Content []ResponseContent `json:"content"`
}

const (
	API_URL           string = "https://api.anthropic.com/v1/messages"
	ANTHROPIC_VERSION string = "2023-06-01"
	CONTENT_TYPE      string = "application/json"
	MODEL             string = "claude-sonnet-4-6"
	MAX_TOKENS        uint   = 4096
)

func request(ctx context.Context, prompt string) (*http.Response, error) {
	requestBody := RequestBody{
		Model:     MODEL,
		MaxTokens: MAX_TOKENS,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonRequestBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	jsonRequestBodyBuffer := bytes.NewBuffer(jsonRequestBody)

	apiToken := os.Getenv("CLAUDE_API_KEY")
	request, err := http.NewRequestWithContext(ctx, "POST", API_URL, jsonRequestBodyBuffer)
	if err != nil {
		return nil, err
	}

	request.Header.Add("content-type", CONTENT_TYPE)
	request.Header.Add("anthropic-version", ANTHROPIC_VERSION)
	request.Header.Add("x-api-key", apiToken)

	return http.DefaultClient.Do(request)
}

func createLearnWordPrompt(word string, languages []string) string {
	languagesList := strings.Join(languages, ", ")

	template := `
Przetłumacz słowo "%s" na języki: %s.
Dla każdego języka podaj przykładowe zdanie, a także tłumaczenie na język polski.
Pamiętaj o rodzajnikach, liczbie mnogiej oraz idiomach związanych z podanym słówkiem.
Unikaj w odpowiedzi tabel i innych bogatych form odpowiedzi. Emoji są mile widziane.

Format odpowiedzi:

Słówko: ...

Język: ...
Liczba pojedyncza: ...
Liczba mnoga: ...
Przykład zdania: ...
Tłumaczenie: ...
Wyrażenie idiomatyczne: ...
Tłumaczenie wyrażenia idiomatycznego: ...`

	return fmt.Sprintf(template, word, languagesList)
}

func MakeNewWord(ctx context.Context, word string, languages []string) (*ResponseBody, error) {
	response, err := request(ctx, createLearnWordPrompt(word, languages))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	responseBody := new(ResponseBody)

	err = json.Unmarshal(body, &responseBody)
	if err != nil {
		return nil, err
	}

	return responseBody, nil
}
