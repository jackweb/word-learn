package main

import (
	"fmt"
	"strings"
	"word-learn/telegram"
)

type Handler func(botContext, telegram.GetUpdatesResult) error
type CommandHandlers map[string]Handler

func initHandlers() CommandHandlers {
	handlers := make(CommandHandlers)

	handlers["word"] = func(bc botContext, gur telegram.GetUpdatesResult) error {
		word := gur.Message.Text[len("word "):]

		if err := bc.AddWord(word); err != nil {
			return err
		}

		return nil
	}
	handlers["langs"] = func(bc botContext, gur telegram.GetUpdatesResult) error {
		langs := gur.Message.Text[len("langs "):]

		bc.Languages = strings.Split(langs, ", ")
		err := bc.Database.SetLanguages(bc.Languages)
		if err != nil {
			return err
		}

		message := fmt.Sprintf("Changed languages to %s", langs)
		chatId := ToString(gur.Message.Chat.Id)

		err = telegram.SendMessage(message, chatId)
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
