package commands

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"gopenk/internal/utils"
)

var urlPattern = regexp.MustCompile(`^https?://\S+`)

type mediaItem struct {
	URL string `json:"url"`
}

type igResponse struct {
	Data []mediaItem `json:"data"`
}

type twitterResponse struct {
	Media []mediaItem `json:"media"`
}

type downloaderSpec struct {
	apiBase  string
	filename string
	fetchURL func(ctx context.Context, endpoint string) (string, error)
}

var instagramSpec = downloaderSpec{
	apiBase:  "https://api.ryzendesu.vip/api/downloader/igdl?url=",
	filename: "instagram.mp4",
	fetchURL: func(ctx context.Context, endpoint string) (string, error) {
		var res igResponse
		if err := utils.GetJSON(ctx, endpoint, &res); err != nil {
			return "", err
		}
		if len(res.Data) == 0 || res.Data[0].URL == "" {
			return "", fmt.Errorf("no media returned from instagram api")
		}
		return res.Data[0].URL, nil
	},
}

var twitterSpec = downloaderSpec{
	apiBase:  "https://api.ryzendesu.vip/api/downloader/twitter?url=",
	filename: "twitter.mp4",
	fetchURL: func(ctx context.Context, endpoint string) (string, error) {
		var res twitterResponse
		if err := utils.GetJSON(ctx, endpoint, &res); err != nil {
			return "", err
		}
		if len(res.Media) == 0 || res.Media[0].URL == "" {
			return "", fmt.Errorf("no media returned from twitter api")
		}
		return res.Media[0].URL, nil
	},
}

func (r *Router) handleDownload(s *discordgo.Session, m *discordgo.MessageCreate, args []string, spec downloaderSpec) {
	if len(args) < 2 || !urlPattern.MatchString(args[1]) {
		return
	}

	targetURL := args[1]
	caption := strings.Join(args[2:], " ")
	authorName := displayAuthorName(m)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	endpoint := spec.apiBase + url.QueryEscape(targetURL)
	mediaURL, err := spec.fetchURL(ctx, endpoint)
	if err != nil {
		log.Printf("downloader error (%s): %v", spec.filename, err)
		r.sendError(s, m.ChannelID)
		return
	}

	if err := s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
		log.Printf("failed to delete original message: %v", err)
	}

	size, err := utils.GetFileSize(ctx, mediaURL)
	if err != nil || size > utils.DiscordFileLimit {
		sendFallbackLink(s, m.ChannelID, caption, mediaURL)
		return
	}

	stream, err := utils.OpenStream(ctx, mediaURL)
	if err != nil {
		log.Printf("failed to open media stream: %v", err)
		r.sendError(s, m.ChannelID)
		return
	}
	defer stream.Close()

	_, err = s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
		Content: fmt.Sprintf("%s\n-# %s", caption, authorName),
		Files: []*discordgo.File{
			{
				Name:   spec.filename,
				Reader: stream,
			},
		},
	})
	if err != nil {
		var restErr *discordgo.RESTError
		if errors.As(err, &restErr) && restErr.Message != nil && restErr.Message.Code == 40005 {
			sendFallbackLink(s, m.ChannelID, caption, mediaURL)
			return
		}
		log.Printf("failed to send media attachment: %v", err)
		r.sendError(s, m.ChannelID)
	}
}

func sendFallbackLink(s *discordgo.Session, channelID, caption, rawURL string) {
	label := caption
	if label == "" {
		label = "_"
	}
	modifiedURL := strings.ReplaceAll(rawURL, "dl=1", "dl=0")
	_, _ = s.ChannelMessageSend(channelID, fmt.Sprintf("[%s](%s)", label, modifiedURL))
}

func (r *Router) sendError(s *discordgo.Session, channelID string) {
	msg := "Error, coba lagi!."
	if r.cfg.OwnerID != "" {
		msg = fmt.Sprintf("Error, coba lagi!. ||<@%s>||", r.cfg.OwnerID)
	}
	_, _ = s.ChannelMessageSend(channelID, msg)
}

func displayAuthorName(m *discordgo.MessageCreate) string {
	if m.Member != nil && m.Member.Nick != "" {
		return m.Member.Nick
	}
	return m.Author.Username
}
