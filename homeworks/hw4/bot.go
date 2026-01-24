package main

import (
	"context"
	"fmt"
	handlers "hw4/tasks"
	"log"
	"net/http"

	tgbotapi "github.com/skinass/telegram-bot-api/v5"
)

var (
	BotToken   = "8307370053:AAF2EyfSIE6Hub0tMKyNSDl1U_wEJh0qfwo" // для тестов
	WebhookURL = "http://127.0.0.1:8081"                          // для тестов
	port       = "8081"                                           // для тестов
)

func startTaskBot(_ context.Context) error {
	bot, err := tgbotapi.NewBotAPI(BotToken)
	if err != nil {
		log.Fatalf("NewBotAPI failed: %s", err)
	}

	bot.Debug = true
	fmt.Printf("Authorized on account %s\n", bot.Self.UserName)

	wh, err := tgbotapi.NewWebhook(WebhookURL)
	if err != nil {
		log.Fatalf("NewWebhook failed: %s", err)
	}

	_, err = bot.Request(wh)
	if err != nil {
		log.Fatalf("SetWebhook failed: %s", err)
	}

	updates := bot.ListenForWebhook("/")

	http.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all is working"))
	})

	go func() {
		log.Fatalln("http err:", http.ListenAndServe(":"+port, nil))
	}()
	fmt.Println("start listen :" + port)

	taskManager := handlers.NewTaskManager()

	for update := range updates {
		log.Printf("Received message: %s from user %d\n",
			update.Message.Text, update.Message.From.ID)

		if update.Message == nil {
			continue
		}

		responses := handlers.HandleCommand(taskManager, update.Message)

		for chatID, response := range responses {
			msg := tgbotapi.NewMessage(chatID, response)
			bot.Send(msg)
		}

	}

	return nil
}

func main() {
	err := startTaskBot(context.Background())
	if err != nil {
		panic(err)
	}
}
