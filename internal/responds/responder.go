package responds

import (
	"fmt"
	"log"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	zakeID   = "619126365785948192"
	parisID  = "695817459206324265"
	hytrinID = "465096085224947722"
	pmimirID = "615160869743099914"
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
		if err := s.MessageReactionAdd(m.ChannelID, m.ID, normalizeReactionEmoji(emoji)); err != nil {
			log.Printf("failed to add reaction %q: %v", emoji, err)
		}
	}

	replies := rule.Replies
	if custom, ok := rule.UserReplies[m.Author.ID]; ok && len(custom) > 0 {
		replies = custom
	}

	if len(replies) > 0 {
		choice := replies[rand.IntN(len(replies))]
		reply := strings.ReplaceAll(choice, "{user}", strings.ToLower(m.Author.Username))
		_, _ = s.ChannelMessageSend(m.ChannelID, reply)
	}

	if rule.SundayReminder {
		sendSundayReminder(s, m.ChannelID)
	}
}

func handlePing(s *discordgo.Session, m *discordgo.MessageCreate) {
	latencyMs := time.Since(m.Timestamp).Milliseconds()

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
	case hytrinID:
		_, _ = s.ChannelMessageSend(m.ChannelID, "https://klipy.com/gifs/godzilla-gojira-2")
	}
}

// normalizeReactionEmoji converts Discord message format (<:name:id> or <a:name:id>)
// to the reaction API format (name:id), leaving unicode emojis unchanged.
func normalizeReactionEmoji(emoji string) string {
	if strings.HasPrefix(emoji, "<a:") && strings.HasSuffix(emoji, ">") {
		return strings.TrimSuffix(strings.TrimPrefix(emoji, "<a:"), ">")
	}
	if strings.HasPrefix(emoji, "<:") && strings.HasSuffix(emoji, ">") {
		return strings.TrimSuffix(strings.TrimPrefix(emoji, "<:"), ">")
	}
	return emoji
}
