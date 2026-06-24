package main

import (
	"context"
	"word-learn/claude"
	"word-learn/database"
	"word-learn/telegram"
)

type botContext struct {
	Languages    []string
	Database     *database.Database
	lastUpdateId int64
	Handlers     CommandHandlers
}

func NewBotContext(ctx context.Context, db *database.Database) (*botContext, error) {
	languages, err := db.GetLanguages()
	if err != nil {
		return nil, err
	}

	botCtx := &botContext{
		Languages:    languages,
		Database:     db,
		lastUpdateId: int64(0),
		Handlers:     initHandlers(ctx),
	}

	return botCtx, nil
}

func (bot *botContext) PreconsumeUpdates(ctx context.Context) error {
	updates, err := telegram.FetchUpdates(ctx, "0")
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

func (bot *botContext) HandleTelegramUpdates(ctx context.Context) error {
	updates, err := telegram.FetchUpdates(ctx, ToString(bot.lastUpdateId+1))
	if err != nil {
		return err
	}

	for _, result := range updates.Result {
		if result.UpdateId > bot.lastUpdateId {
			bot.lastUpdateId = result.UpdateId
		}

		handler := bot.Handlers.Match(result.Message.Text)

		if err := handler(*bot, result); err != nil {
			return err
		}
	}

	return nil
}

func (bot *botContext) NextWord(ctx context.Context, chatId string) error {
	word, err := bot.Database.GetWord()
	if err != nil {
		return err
	}

	responseBody, err := claude.MakeNewWord(ctx, word, bot.Languages)
	if err != nil {
		return err
	}

	err = telegram.SendMessage(ctx, responseBody.Content[0].Text, chatId)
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

func (bot *botContext) HasWord(word string) (bool, error) {
	return bot.Database.HasWord(word)
}
