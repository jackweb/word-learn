package main

import (
	"context"
	"fmt"
	"strings"
	"word-learn/telegram"
)

type Handler func(botContext, telegram.GetUpdatesResult) error
type CommandHandlers map[string]Handler

func initHandlers(ctx context.Context) CommandHandlers {
	handlers := make(CommandHandlers)

	handlers["word"] = func(bc botContext, gur telegram.GetUpdatesResult) error {
		word := gur.Message.Text[len("word "):]
		chatId := ToString(gur.Message.Chat.Id)

		exists, err := bc.HasWord(word)
		if err != nil {
			return err
		}
		if exists {
			message := "This word already exists"
			if err := telegram.SendMessage(ctx, message, chatId); err != nil {
				return err
			}

			return nil
		}

		if err := bc.AddWord(word); err != nil {
			return err
		}

		message := fmt.Sprintf("New word added: %s", word)

		err = telegram.SendMessage(ctx, message, chatId)
		if err != nil {
			return err
		}

		return nil
	}
	handlers["langs"] = func(bc botContext, gur telegram.GetUpdatesResult) error {
		langs := gur.Message.Text[len("langs "):]
		chatId := ToString(gur.Message.Chat.Id)

		bc.Languages = strings.Split(langs, ", ")
		err := bc.Database.SetLanguages(bc.Languages)
		if err != nil {
			return err
		}

		message := fmt.Sprintf("Changed languages to %s", langs)

		err = telegram.SendMessage(ctx, message, chatId)
		if err != nil {
			return err
		}

		return nil
	}

	return handlers
}

func (handlers CommandHandlers) Match(text string) Handler {
	for key, value := range handlers {
		if strings.HasPrefix(text, key+" ") {
			return value
		}
	}

	return func(bc botContext, gur telegram.GetUpdatesResult) error {
		return nil
	}
}
