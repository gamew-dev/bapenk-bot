package responds

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	zakeID  = "619126365785948192"
	parisID = "695817459206324265"
)

var keywordMap = make(map[string]*Rule)

func init() {
	for i := range responseRules {
		rule := &responseRules[i]
		for _, kw := range rule.Keywords {
			keywordMap[strings.ToLower(kw)] = rule
		}
	}
}

func Handle(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	key := strings.ToLower(strings.TrimSpace(m.Content))
	if key == "" {
		return false
	}

	switch key {
	case "ping":
		handlePing(s, m)
		return true
	case "test":
		handleTest(s, m)
		return true
	}

	rule, ok := keywordMap[key]
	if !ok {
		return false
	}

	executeRule(s, m, rule)
	return true
}

func executeRule(s *discordgo.Session, m *discordgo.MessageCreate, rule *Rule) {
	if rule.DeleteOriginal {
		_ = s.ChannelMessageDelete(m.ChannelID, m.ID)
	}

	for _, emoji := range rule.Reactions {
		_ = s.MessageReactionAdd(m.ChannelID, m.ID, emoji)
	}

	if len(rule.Replies) > 0 {
		choice := rule.Replies[rand.IntN(len(rule.Replies))]
		reply := strings.ReplaceAll(choice, "{user}", strings.ToLower(m.Author.Username))
		_, _ = s.ChannelMessageSend(m.ChannelID, reply)
	}

	if rule.SundayReminder {
		sendSundayReminder(s, m.ChannelID)
	}
}

func handlePing(s *discordgo.Session, m *discordgo.MessageCreate) {
	createdAt, err := discordgo.SnowflakeTimestamp(m.ID)
	var latencyMs int64
	if err == nil {
		latencyMs = time.Since(createdAt).Milliseconds()
	}

	status := "Nice! <a:lic:884363894519394304>"
	if latencyMs > 500 {
		status = "bot lag"
	}

	flavor := pingReplies[rand.IntN(len(pingReplies))]
	msg := fmt.Sprintf(":mega: *%s* - My ping: **%d** ms (%s)", flavor, latencyMs, status)
	_, _ = s.ChannelMessageSend(m.ChannelID, msg)
	sendSundayReminder(s, m.ChannelID)
}

func handleTest(s *discordgo.Session, m *discordgo.MessageCreate) {
	switch m.Author.ID {
	case parisID:
		now := time.Now()
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Hari %d Jam %d", int(now.Weekday()), now.Hour()))
		sendSundayReminder(s, m.ChannelID)
	case zakeID:
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nggeh ada apa?")
	}
}
