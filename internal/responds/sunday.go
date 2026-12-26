package responds

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

const sundayReminderMsg = "bsok senin <:mengsad:881562924169195550>"

func sendSundayReminder(s *discordgo.Session, channelID string) {
	if time.Now().Weekday() == time.Sunday {
		_, _ = s.ChannelMessageSend(channelID, sundayReminderMsg)
	}
}
