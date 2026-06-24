package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
	"word-learn/database"
)

func main() {
	chatId := os.Getenv("CHAT_ID")
	dbUsername := os.Getenv("MYSQL_USERNAME")
	dbPassword := os.Getenv("MYSQL_PASSWORD")
	dbName := os.Getenv("MYSQL_DATABASE")

	db, err := database.Connect(dbUsername, dbPassword, dbName)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	botCtx, err := NewBotContext(ctx, db)
	if err != nil {
		panic(err)
	}

	sendTicker := time.NewTicker(4 * time.Hour)
	recvTicker := time.NewTicker(2 * time.Second)

	botCtx.PreconsumeUpdates(ctx)

	for {
		select {
		case <-ctx.Done():
			println("Bye")
			return
		case <-sendTicker.C:
			if err := botCtx.NextWord(ctx, chatId); err != nil {
				if !errors.Is(err, context.Canceled) {
					panic(err)
				}
			}
		case <-recvTicker.C:
			if err := botCtx.HandleTelegramUpdates(ctx); err != nil {
				if !errors.Is(err, context.Canceled) {
					panic(err)
				}
			}
		}
	}

}

func ToString(number int64) string {
	return strconv.FormatInt(number, 10)
}
