package commands

import (
	"strings"

	"github.com/bwmarrin/discordgo"
)

// isi slash komen, tpi bapenk nth gbisa"
var SlashCommands = []*discordgo.ApplicationCommand{
	{
		Name:        "gempa",
		Description: "Menampilkan informasi gempa bumi terbaru (major) dari BMKG",
	},
}

// handling slash komen
func HandleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	switch i.ApplicationCommandData().Name {
	case "gempa":
		handleGempa(s, i)
	}
}

// handle mengecek + jalanin commandny
// returns true kalo cocok
func Handle(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	content := strings.TrimSpace(m.Content)

	// say
	if content == ".say" || strings.HasPrefix(content, ".say ") {
		handleSay(s, m)
		return true
	}

	// gempa
	if strings.EqualFold(content, ".gempa") {
		handleGempaText(s, m)
		return true
	}
	return false
}
