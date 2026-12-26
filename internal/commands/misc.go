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
	_, _ = s.ChannelMessageSend(m.ChannelID, text)
}
