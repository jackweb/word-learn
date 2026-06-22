package main

import (
	"context"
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

	botCtx := botContext{
		Languages:    []string{"angielski", "niemiecki", "hiszpański"},
		Database:     db,
		lastUpdateId: int64(0),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sendTicker := time.NewTicker(4 * time.Hour)
	recvTicker := time.NewTicker(2 * time.Second)

	botCtx.Consume()

	for {
		select {
		case <-ctx.Done():
			println("Bye")
			return
		case <-sendTicker.C:
			if err := botCtx.NextWord(chatId); err != nil {
				panic(err)
			}
		case <-recvTicker.C:
			if err := botCtx.HandleTelegram(); err != nil {
				panic(err)
			}
		}
	}

}

func ToString(number int64) string {
	return strconv.FormatInt(number, 10)
}
