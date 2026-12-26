package commands

import (
	"strings"

	"github.com/bwmarrin/discordgo"

	"gopenk/internal/core"
)

type Router struct {
	cfg *core.Config
}

// NewRouter mbuat command Router ngikut config
func NewRouter(cfg *core.Config) *Router {
	return &Router{cfg: cfg}
}

// handle mengecek + jalanin commandny
// returns true kalo cocok
func (r *Router) Handle(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	content := strings.TrimSpace(m.Content)
	if content == "" {
		return false
	}

	if content == ".say" || strings.HasPrefix(content, ".say ") {
		handleSay(s, m)
		return true
	}

	fields := strings.Fields(content)
	first := strings.ToLower(fields[0])
	prefix := strings.ToLower(r.cfg.Prefix)
	if !strings.HasPrefix(first, prefix) {
		return false
	}

	cmd := strings.TrimPrefix(first, prefix)
	switch cmd {
	case "ig":
		r.handleDownload(s, m, fields, instagramSpec)
		return true
	case "x":
		r.handleDownload(s, m, fields, twitterSpec)
		return true
	default:
		return false
	}
}
