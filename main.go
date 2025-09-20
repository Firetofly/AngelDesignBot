package main

import (
	"fmt"
	"log"
	"os"
	"time"

	config "angeldesingbot/config"

	tele "gopkg.in/telebot.v4"
)

func main() {

	greeting := "Добро пожаловать, %s !🎉\n\n" +
		"Этот бот создан, чтобы упростить процесс подачи заявки на разработку сайта.\n" +
		"Ответьте на несколько вопросов и мы сможем обсудить проект в деталях.\n" +
		"Опрос займёт 1-2 минуты"
	start := "/start"

	config.InitLogger(false)
	defer config.Logger.Sync()

	token := os.Getenv("AFToken")

	if token == "" {
		config.Logger.Fatalln("Telegram token doesn't exists")
	}

	pref := tele.Settings{
		Token:  token,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
		OnError: func(err error, ctx tele.Context) {
			config.Logger.Errorw("Bot throws error",
				"error", err,
				"user_id", ctx.Sender().ID,
				"text", ctx.Text(),
			)
		},
	}

	bot, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal(err)
		return
	}

	// Middleware для логирования всех входящих сообщений
	bot.Use(func(next tele.HandlerFunc) tele.HandlerFunc {
		return func(c tele.Context) error {
			config.Logger.Infow("Incomming message",
				"user_id", c.Sender().ID,
				"username", c.Sender().Username,
				"text", c.Text(),
				"chat_id", c.Chat().ID,
			)
			return next(c)
		}
	})

	//mainMenu
	mainMenu := &tele.ReplyMarkup{ResizeKeyboard: true}
	btnRequest := mainMenu.Text("Оформить заявку")

	mainMenu.Reply(mainMenu.Row(btnRequest))

	bot.Handle(start, func(c tele.Context) error {
		imagePath := "808249f3-f29f-4771-bd9c-5d89b6b4b63d.png"

		if _, err := os.Stat(imagePath); os.IsNotExist(err) {
			config.Logger.Errorln("Image has not found for path %s", imagePath)
		}
		photo := &tele.Photo{
			File:    tele.FromDisk(imagePath),
			Caption: fmt.Sprintf(greeting, c.Sender().FirstName),
		}

		_, err := bot.Send(c.Sender(), photo, mainMenu)
		if err != nil {
			return c.Send("❌ Ошибка при отправке изображения")
		}
		return nil
	})

	bot.Handle(&btnRequest, func(c tele.Context) error {
		onePage := "Одностраничный сайт"
		multiPage := "Много страничный сайт"
		webMarket := "Интернет магазин"
		webEvent := "Сайт событие"
		reDesign := "Редизайн сайта"
		idk := "Я не знаю, нужна помощь с выбором"

		options := &tele.ReplyMarkup{ResizeKeyboard: true}

		btnOnePage := options.Data(onePage, "one_page")
		btnMultiPage := options.Data(multiPage, "multi_page")
		btnWebMarket := options.Data(webMarket, "web_market")
		btnWebEvent := options.Data(webEvent, "web_event")
		btnRedesign := options.Data(reDesign, "redesign")
		btnIdk := options.Data(idk, "dont_know")

		options.Inline(
			options.Row(btnOnePage),
			options.Row(btnMultiPage),
			options.Row(btnWebMarket),
			options.Row(btnWebEvent),
			options.Row(btnRedesign),
			options.Row(btnIdk),
		)

		c.Send("Какой сайт вам нужен?👨‍💻", options)
		return nil
	})

	bot.Handle(tele.OnText, func(c tele.Context) error {
		return c.Send("Используйте кнопки ниже или команду /start", mainMenu)
	})

	config.Logger.Info("Bot started")
	bot.Start()
}
