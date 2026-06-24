package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
)

const (
	API_URL string = "https://api.telegram.org/bot"
)

type GetUpdatesResultMessageFrom struct {
	Username string `json:"username"`
	IsBot    bool   `json:"is_bot"`
}

type GetUpdatesResultChat struct {
	Id   int64  `json:"id"`
	Type string `json:"type"`
}

type GetUpdatesResultMessage struct {
	From GetUpdatesResultMessageFrom `json:"from"`
	Chat GetUpdatesResultChat        `json:"chat"`
	Text string                      `json:"text"`
	Date int64                       `json:"date"`
}

type GetUpdatesResultPollOption struct {
	Text       string `json:"text"`
	VoterCount int64  `json:"voter_count"`
}

type GetUpdatesResultPoll struct {
	Id                string                       `json:"id"`
	Question          string                       `json:"question"`
	Options           []GetUpdatesResultPollOption `json:"options"`
	TotalVoterCounter int64                        `json:"total_voter_count"`
	IsClosed          bool                         `json:"is_closed"`
}

type GetUpdatesResult struct {
	UpdateId int64                   `json:"update_id"`
	Message  GetUpdatesResultMessage `json:"message"`
	Poll     GetUpdatesResultPoll    `json:"poll"`
}

type GetUpdates struct {
	Result []GetUpdatesResult `json:"result"`
}

func request(ctx context.Context, method, params string) (*http.Response, error) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")

	request, err := http.NewRequestWithContext(ctx, "GET", API_URL+token+"/"+method+"?"+params, nil)
	if err != nil {
		return nil, err
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func sendMessageParams(text, chatId string) string {
	return "text=" + encode(text) + "&chat_id=" + encode(chatId)
}

func getUpdatesParams(updateId string) string {
	return "offset=" + encode(updateId)
}

func encode(text string) string {
	return url.QueryEscape(text)
}

func SendMessage(ctx context.Context, text, chatId string) error {
	params := sendMessageParams(text, chatId)
	_, err := request(ctx, "sendMessage", params)
	return err
}

func FetchUpdates(ctx context.Context, updatedId string) (GetUpdates, error) {
	getUpdates := GetUpdates{}

	params := getUpdatesParams(updatedId)
	response, err := request(ctx, "getUpdates", params)
	if err != nil {
		return getUpdates, err
	}
	defer response.Body.Close()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return getUpdates, err
	}

	err = json.Unmarshal(data, &getUpdates)
	if err != nil {
		return getUpdates, err
	}

	return getUpdates, nil
}
