package main

import (
	"fmt"
	"strings"
	"word-learn/claude"
	"word-learn/database"
	"word-learn/telegram"
)

type botContext struct {
	Languages    []string
	Database     *database.Database
	lastUpdateId int64
}

func (bot *botContext) Consume() error {
	updates, err := telegram.FetchUpdates("0")
	if err != nil {
		return err
	}

	for _, update := range updates.Result {
		if update.UpdateId > bot.lastUpdateId {
			bot.lastUpdateId = update.UpdateId
		}
	}

	return nil
}

func (bot *botContext) HandleTelegram() error {
	updates, err := telegram.FetchUpdates(ToString(bot.lastUpdateId + 1))
	if err != nil {
		return err
	}

	langsPrefix := "langs "
	wordPrefix := "word "

	for _, result := range updates.Result {
		if result.UpdateId > bot.lastUpdateId {
			bot.lastUpdateId = result.UpdateId
		}

		if strings.HasPrefix(result.Message.Text, langsPrefix) {
			langs := result.Message.Text[len(langsPrefix):]

			bot.Languages = strings.Split(langs, ", ")
			err = bot.Database.SetLanguages(bot.Languages)
			if err != nil {
				return err
			}

			err = telegram.SendMessage(fmt.Sprintf("Changed languages to %s", langs), ToString(result.Message.Chat.Id))
			if err != nil {
				return err
			}
		} else if strings.HasPrefix(result.Message.Text, wordPrefix) {
			word := result.Message.Text[len(wordPrefix):]

			if err := bot.AddWord(word); err != nil {
				return err
			}
		}
	}

	return nil
}

func (bot *botContext) NextWord(chatId string) error {
	word, err := bot.Database.GetWord()
	if err != nil {
		return err
	}

	responseBody, err := claude.MakeNewWord(word, bot.Languages)
	if err != nil {
		return err
	}

	err = telegram.SendMessage(responseBody.Content[0].Text, chatId)
	if err != nil {
		return err
	}

	err = bot.Database.SentWord(word, responseBody.Content[0].Text)
	if err != nil {
		return err
	}

	return nil
}

func (bot *botContext) AddWord(word string) error {
	return bot.Database.AddWord(word)
}
