package stock

import (
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const explainCallbackPrefix = "explain:"

func (h *Handler) handleExplain(chatID int64) {
	docs, err := h.indicatorRepo.All()
	if err != nil {
		log.Printf("handleExplain: %v", err)
		h.send(chatID, "❌ Gagal memuat daftar indikator.")
		return
	}

	rows := make([][]tgbotapi.InlineKeyboardButton, 0, (len(docs)+1)/2)
	for i := 0; i < len(docs); i += 2 {
		row := []tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData(docs[i].Label, explainCallbackPrefix+docs[i].Key),
		}
		if i+1 < len(docs) {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(docs[i+1].Label, explainCallbackPrefix+docs[i+1].Key))
		}
		rows = append(rows, row)
	}

	msg := tgbotapi.NewMessage(chatID,
		"📚 *Penjelasan Indikator Teknikal*\n\n"+
			"Bot ini menggunakan 7 indikator yang dikombinasikan menjadi *skor 0–15*. "+
			"Semakin tinggi skor, semakin banyak indikator yang menunjukkan kondisi oversold.\n\n"+
			"Tap indikator di bawah untuk penjelasan lengkap beserta alasan threshold-nya:",
	)
	msg.ParseMode = tgbotapi.ModeMarkdown
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	if _, err := h.bot.Send(msg); err != nil {
		log.Printf("handleExplain send: %v", err)
	}
}

func (h *Handler) handleExplainCallback(cb *tgbotapi.CallbackQuery) {
	h.bot.Request(tgbotapi.NewCallback(cb.ID, ""))

	key := strings.TrimPrefix(cb.Data, explainCallbackPrefix)
	doc, err := h.indicatorRepo.Get(key)
	if err != nil {
		log.Printf("handleExplainCallback %s: %v", key, err)
		h.send(cb.Message.Chat.ID, "❌ Penjelasan tidak ditemukan.")
		return
	}
	h.send(cb.Message.Chat.ID, doc.Text)
}
