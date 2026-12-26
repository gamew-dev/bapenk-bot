package commands

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

func handleSay(s *discordgo.Session, m *discordgo.MessageCreate) {
	text := strings.TrimSpace(strings.TrimPrefix(m.Content, ".say"))
	if text == "" {
		text = ".say"
	}
	_, _ = s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
		Content: text,
		// kosong = @everyone/role/user ga ke-ping
		AllowedMentions: &discordgo.MessageAllowedMentions{},
	})
}
