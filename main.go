package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// ==================== Структура фильма ====================
type Movie struct {
	Title   string
	Watched bool
}

var (
	dataFile   = "movies.json"
	queue      []Movie
	userAction = make(map[int64]string) // хранит текущее действие пользователя ("mark", "delete" или "adding")
)

// ==================== Работа с данными ====================

func loadData() {
	file, err := os.ReadFile(dataFile)
	if err == nil {
		if err := json.Unmarshal(file, &queue); err != nil {
			log.Println("Ошибка чтения JSON:", err)
		}
	}
}

func saveData() {
	data, err := json.MarshalIndent(queue, "", "  ")
	if err == nil {
		_ = os.WriteFile(dataFile, data, 0644)
	}
}

// ==================== Форматирование вывода ====================

func formatList() string {
	if len(queue) == 0 {
		return "🎬 Список пуст. Добавь фильм кнопкой ниже."
	}

	var result strings.Builder
	for i, movie := range queue {
		status := ""
		if movie.Watched {
			status = " ✅"
		}
		result.WriteString(fmt.Sprintf("%d. %s%s\n", i+1, movie.Title, status))
	}
	return result.String()
}

// ==================== Случайный фильм ====================

func getRandomUnwatchedMovie() *Movie {
	var unwatched []Movie
	for _, m := range queue {
		if !m.Watched {
			unwatched = append(unwatched, m)
		}
	}
	if len(unwatched) == 0 {
		return nil
	}
	rand.Seed(time.Now().UnixNano())
	idx := rand.Intn(len(unwatched))
	return &unwatched[idx]
}

// ==================== Клавиатуры ====================

// Главное меню (ReplyKeyboard)
func buildMainMenu() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("➕ Добавить фильм"),
			tgbotapi.NewKeyboardButton("📋 Список фильмов"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("✅ Отметить/Снять отметку"),
			tgbotapi.NewKeyboardButton("🗑 Удалить фильм"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🎲 Случайный фильм"),
			tgbotapi.NewKeyboardButton("🧹 Очистить список"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("ℹ️ Помощь"),
		),
	)
}

// Кнопки выбора фильма по названию
func buildMovieListButtons() tgbotapi.InlineKeyboardMarkup {
	if len(queue) == 0 {
		return tgbotapi.NewInlineKeyboardMarkup()
	}

	var rows [][]tgbotapi.InlineKeyboardButton
	for _, movie := range queue {
		text := movie.Title
		if movie.Watched {
			text += " ✅"
		}
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(text, "choose:"+movie.Title),
		))
	}
	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⬅️ Назад", "menu:back"),
	))
	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// ==================== Основная логика ====================

func main() {
	// ✅ Токен вставлен напрямую
	token := "7324382841:AAGdl0-A-mv5_38Zf1qESD6gtNOquM1tnjU"

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = false
	log.Printf("Бот запущен как %s", bot.Self.UserName)

	loadData()

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		// ========== Текстовые сообщения ==========
		if update.Message != nil {
			chatID := update.Message.Chat.ID
			text := strings.TrimSpace(update.Message.Text)

			switch text {
			case "/start", "▶️ Start":
				msg := tgbotapi.NewMessage(chatID, "👋 Алина, привет! Меня создали, чтобы помочь вести список хороших фильмов, а когда замечательные фильмы закончатся - меня сразу же удалят за ненадобностью... 😔. \nВоооооот")
				msg.ReplyMarkup = buildMainMenu()
				bot.Send(msg)

			case "➕ Добавить фильм":
				msg := tgbotapi.NewMessage(chatID, "✍️ Введи название фильма:")
				bot.Send(msg)
				userAction[chatID] = "adding"

			case "📋 Список фильмов":
				msg := tgbotapi.NewMessage(chatID, formatList())
				msg.ReplyMarkup = buildMainMenu()
				bot.Send(msg)

			case "✅ Отметить/Снять отметку":
				if len(queue) == 0 {
					msg := tgbotapi.NewMessage(chatID, "📭 Список пуст.")
					bot.Send(msg)
					continue
				}
				userAction[chatID] = "mark"
				msg := tgbotapi.NewMessage(chatID, "Выбери фильм, чтобы отметить или снять отметку:")
				keyboard := buildMovieListButtons()
				msg.ReplyMarkup = keyboard
				bot.Send(msg)

			case "🗑 Удалить фильм":
				if len(queue) == 0 {
					msg := tgbotapi.NewMessage(chatID, "📭 Список пуст.")
					bot.Send(msg)
					continue
				}
				userAction[chatID] = "delete"
				msg := tgbotapi.NewMessage(chatID, "Выбери фильм, который хочешь удалить:")
				keyboard := buildMovieListButtons()
				msg.ReplyMarkup = keyboard
				bot.Send(msg)

			case "🎲 Случайный фильм":
				movie := getRandomUnwatchedMovie()
				if movie == nil {
					msg := tgbotapi.NewMessage(chatID, "📭 Нет непросмотренных фильмов.")
					msg.ReplyMarkup = buildMainMenu()
					bot.Send(msg)
				} else {
					msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("🎲 Сегодня смотрим: *\"%s\"*!", movie.Title))
					msg.ParseMode = "Markdown"
					msg.ReplyMarkup = buildMainMenu()
					bot.Send(msg)
				}

			case "🧹 Очистить список":
				queue = []Movie{}
				saveData()
				msg := tgbotapi.NewMessage(chatID, "🧹 Список очищен!")
				msg.ReplyMarkup = buildMainMenu()
				bot.Send(msg)

			case "ℹ️ Помощь":
				text := "📖 *Помощь*\n\n" +
					"Я помогу тебе вести список фильмов.\n\n" +
					"Доступные действия:\n" +
					"• ➕ Добавить фильм\n" +
					"• 📋 Показать список\n" +
					"• ✅ Отметить или снять отметку\n" +
					"• 🗑 Удалить фильм\n" +
					"• 🎲 Предложить случайный непросмотренный фильм\n" +
					"• 🧹 Очистить список"
				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = "Markdown"
				msg.ReplyMarkup = buildMainMenu()
				bot.Send(msg)

			default:
				// Пользователь вводит название фильма
				if userAction[chatID] == "adding" {
					title := text
					if title != "" {
						queue = append(queue, Movie{Title: title})
						saveData()
						msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("🎞️ Фильм *%s* добавлен!", title))
						msg.ParseMode = "Markdown"
						msg.ReplyMarkup = buildMainMenu()
						bot.Send(msg)
					}
					delete(userAction, chatID)
				} else {
					msg := tgbotapi.NewMessage(chatID, "🤔 Я тебя не понял. Используй кнопки ниже 👇")
					msg.ReplyMarkup = buildMainMenu()
					bot.Send(msg)
				}
			}
		}

		// ========== Callback-кнопки ==========
		if update.CallbackQuery != nil {
			data := update.CallbackQuery.Data
			chatID := update.CallbackQuery.Message.Chat.ID

			switch {
			case strings.HasPrefix(data, "menu:"):
				action := strings.TrimPrefix(data, "menu:")
				if action == "back" {
					msg := tgbotapi.NewMessage(chatID, "Главное меню:")
					msg.ReplyMarkup = buildMainMenu()
					bot.Send(msg)
					delete(userAction, chatID)
				}

			case strings.HasPrefix(data, "choose:"):
				title := strings.TrimPrefix(data, "choose:")

				switch userAction[chatID] {
				case "mark":
					for i, m := range queue {
						if m.Title == title {
							queue[i].Watched = !queue[i].Watched
							saveData()
							state := "✅ отмечен как просмотренный"
							if !queue[i].Watched {
								state = "❌ отметка снята"
							}
							callback := tgbotapi.NewCallback(update.CallbackQuery.ID, state)
							bot.Request(callback)

							msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID,
								fmt.Sprintf("🎬 Фильм *%s* %s", title, state))
							msg.ParseMode = "Markdown"
							bot.Send(msg)
							break
						}
					}

				case "delete":
					for i, m := range queue {
						if m.Title == title {
							queue = append(queue[:i], queue[i+1:]...)
							saveData()
							callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "🗑 Удалено")
							bot.Request(callback)

							msg := tgbotapi.NewEditMessageText(chatID, update.CallbackQuery.Message.MessageID,
								fmt.Sprintf("🗑 Фильм *%s* удалён.", title))
							msg.ParseMode = "Markdown"
							bot.Send(msg)
							break
						}
					}
				}
			}
		}
	}
}
