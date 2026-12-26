package commands

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

// handle mengecek + jalanin commandny
// returns true kalo cocok
func Handle(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	content := strings.TrimSpace(m.Content)
	if content == ".say" || strings.HasPrefix(content, ".say ") {
		handleSay(s, m)
		return true
	}
	return false
}
