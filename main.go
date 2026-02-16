package main

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	bot       *tgbotapi.BotAPI
	update    tgbotapi.UpdatesChannel
	chatId    int64
	isPinging bool
}

type MyMaster struct {
	userId int64
}

func main() {
	var tokenString string

	fmt.Print("Enter token: ")
	fmt.Scanln(&tokenString)

	if tokenString == "" {
		fmt.Println("Token can't be empty")
		return
	}

	bot, err := tgbotapi.NewBotAPI(tokenString)
	if err != nil {
		fmt.Println("Can't connect to telegram bot")
		return
	}

	updateConfig := tgbotapi.NewUpdate(0)
	updates := bot.GetUpdatesChan(updateConfig)

	botStruct := newBot(bot, updates)
	botStruct.handler()
}

func newBot(bot *tgbotapi.BotAPI, update tgbotapi.UpdatesChannel) *Bot {
	return &Bot{bot: bot, update: update, chatId: 1, isPinging: false}
}

func (b *Bot) testAlive() {
	b.isPinging = true
	ticker := time.NewTicker(time.Hour * 7 * 24)
	go func() {
		for {
			select {
			case <-ticker.C:
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, "curl", "https://api.ipify.org")
				output, err := cmd.Output()
				if err != nil {
					msg := fmt.Sprintln("Error executing command")
					b.send(msg)
					continue
				}

				if ctx.Err() == context.DeadlineExceeded {
					b.send("My internet is slow")
					continue
				}

				msg := fmt.Sprintf("Online at %+v", string(output))
				b.send(msg)
			}
		}
	}()
}

func (b *Bot) handler() {
	myMaster := &MyMaster{}

	for update := range b.update {

		if update.Message == nil {
			continue
		}

		b.chatId = update.Message.From.ID

		if myMaster.userId == 0 {
			myMaster.userId = update.Message.From.ID
			msg := fmt.Sprintln("You are my master")
			b.send(msg)
		}

		if update.Message.Text == "" {
			continue
		}

		if myMaster.userId != update.Message.From.ID {
			msg := fmt.Sprintln("I already have my master")
			b.send(msg)
			continue
		}

		if !b.isPinging {
			b.testAlive()
		}
		cmd := update.Message.Text
		b.exec(cmd)
	}
}

func (b *Bot) exec(args string) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	result := exec.CommandContext(ctx, "bash", "-c", args)

	go func() {
		b.send("Command terexecuted")
	}()

	res, err := result.Output()
	if err != nil {
		msg := fmt.Sprintf("Command %s not found \n\n %+v", args, err)
		b.send(msg)
		return
	}
	b.send(string(res))

	if ctx.Err() == context.DeadlineExceeded {
		b.send("Process canceled")
		return
	}
}

func (b *Bot) send(msg string) {
	mesg := tgbotapi.NewMessage(b.chatId, msg)
	b.bot.Send(mesg)
}
