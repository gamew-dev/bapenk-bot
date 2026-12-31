package core

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

// handling pesan masuk
// true = ad pesan yg ke urus/masuk
type MessageHandler func(s *discordgo.Session, m *discordgo.MessageCreate) bool

// handling slash comand masuk
type InteractionHandler func(s *discordgo.Session, i *discordgo.InteractionCreate)

// wrapper discord session, config, message handlers
type Bot struct {
	Session            *discordgo.Session
	Config             *Config
	handlers           []MessageHandler
	slashCommands      []*discordgo.ApplicationCommand
	interactionHandler InteractionHandler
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
	session.AddHandler(bot.onInteractionCreate)

	return bot, nil
}

// register SlashCommands
func (b *Bot) RegisterSlashCommands(cmds []*discordgo.ApplicationCommand, handler InteractionHandler) {
	b.slashCommands = cmds
	b.interactionHandler = handler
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

	b.syncSlashCommands(s, r)
}

func (b *Bot) syncSlashCommands(s *discordgo.Session, r *discordgo.Ready) {
	if len(b.slashCommands) == 0 {
		return
	}

	// kalo guild id kosong daftar ke server bot yg di joinin bot
	if b.Config.GuildID != "" {
		if _, err := s.ApplicationCommandBulkOverwrite(r.User.ID, b.Config.GuildID, b.slashCommands); err != nil {
			log.Printf("eror dftar slash command di guild %s: %v", b.Config.GuildID, err)
		} else {
			log.Printf("ok, slash komen di guild %s (%d command)", b.Config.GuildID, len(b.slashCommands))
		}
		return
	}

	log.Printf("mendftrkan %d slash command ke %d", len(b.slashCommands), len(r.Guilds))
	for _, g := range r.Guilds {
		if _, err := s.ApplicationCommandBulkOverwrite(r.User.ID, g.ID, b.slashCommands); err != nil {
			log.Printf("eror dftar slash command di %s: %v", g.ID, err)
		} else {
			log.Printf("ok slash coman guild %s", g.ID)
		}
	}
}

func (b *Bot) onInteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	log.Printf("interaction diterima: type=%d guild=%s", i.Type, i.GuildID)
	if b.interactionHandler != nil {
		b.interactionHandler(s, i)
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
