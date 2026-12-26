package core

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

// handling pesan masuk
// true = ad pesan yg ke urus/masuk
type MessageHandler func(s *discordgo.Session, m *discordgo.MessageCreate) bool

// wrapper discord session, config, message handlers
type Bot struct {
	Session  *discordgo.Session
	Config   *Config
	handlers []MessageHandler
}

// inisialisasi bot
func NewBot(cfg *Config, handlers ...MessageHandler) (*Bot, error) {
	session, err := discordgo.New("Bot " + cfg.Token)
	if err != nil {
		return nil, fmt.Errorf("error: %w", err)
	}

	session.Identify.Intents = discordgo.IntentsGuildMessages |
		discordgo.IntentsDirectMessages |
		discordgo.IntentMessageContent

	bot := &Bot{
		Session:  session,
		Config:   cfg,
		handlers: handlers,
	}

	session.AddHandler(bot.onReady)
	session.AddHandler(bot.onMessageCreate)

	return bot, nil
}

// websocket discord
func (b *Bot) Start() error {
	if err := b.Session.Open(); err != nil {
		return fmt.Errorf("open discord connection: %w", err)
	}
	return nil
}

// graceful close
func (b *Bot) Stop() error {
	return b.Session.Close()
}

func (b *Bot) onReady(s *discordgo.Session, r *discordgo.Ready) {
	log.Printf("akun bot: %s#%s!", r.User.Username, r.User.Discriminator)
	if err := s.UpdateGameStatus(0, b.Config.Activity); err != nil {
		log.Printf("gagal set activity status: %v", err)
	}
}

func (b *Bot) onMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.Bot {
		return
	}

	for _, handler := range b.handlers {
		if handler != nil && handler(s, m) {
			return
		}
	}
}
