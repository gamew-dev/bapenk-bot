package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	bmkgGempaURL    = "https://www.bmkg.go.id/publik/gempa"
	bmkgPortalURL   = "https://www.bmkg.go.id/gempabumi"
	bmkgStaticBase  = "https://static.bmkg.go.id/"
	bmkgLogoURL     = "https://stamet-tanjungpinang.bmkg.go.id/wp-content/uploads/2022/01/logo-bmkg.png"
	gempaEmbedColor = 0x15670f
)

type bmkgResponse struct {
	InfoGempa struct {
		Gempa gempaData `json:"gempa"`
	} `json:"Infogempa"`
}

type gempaData struct {
	Tanggal     string `json:"Tanggal"`
	Jam         string `json:"Jam"`
	DateTime    string `json:"DateTime"`
	Coordinates string `json:"Coordinates"`
	Lintang     string `json:"Lintang"`
	Bujur       string `json:"Bujur"`
	Magnitude   string `json:"Magnitude"`
	Kedalaman   string `json:"Kedalaman"`
	Wilayah     string `json:"Wilayah"`
	Potensi     string `json:"Potensi"`
	Dirasakan   string `json:"Dirasakan"`
	Shakemap    string `json:"Shakemap"`
}

func handleGempa(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	}); err != nil {
		log.Printf("eror defer gempa: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := fetchGempa(ctx)
	if err != nil {
		log.Printf("gagal fetch: %v", err)
		errMsg := "eror ambil data dari BMKG. coba lagi nanti"
		_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &errMsg,
		})
		return
	}

	embed := buildGempaEmbed(res.InfoGempa.Gempa)
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	}); err != nil {
		log.Printf("eror ngirim: %v", err)
		return
	}
	log.Printf("succes")
}

func handleGempaText(s *discordgo.Session, m *discordgo.MessageCreate) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := fetchGempa(ctx)
	if err != nil {
		log.Printf("eror fetch bmkg: %v", err)
		_, _ = s.ChannelMessageSend(m.ChannelID, "eror ambil data dari BMKG. coba lagi nanti.")
		return
	}

	embed := buildGempaEmbed(res.InfoGempa.Gempa)
	if _, err := s.ChannelMessageSendEmbed(m.ChannelID, embed); err != nil {
		log.Printf("eror gempa: %v", err)
	}
}

func buildGempaEmbed(g gempaData) *discordgo.MessageEmbed {
	description := fmt.Sprintf(
		"**informasi**\n"+
			"Gempa bumi __%s__ terjadi pada jam __%s__\n"+
			"%s\n"+
			"%s\n\n"+
			"**Koordinat**\n"+
			"Lintang: %s\n"+
			"Bujur: %s\n"+
			"__Kedalaman: %s__\n"+
			"```\n%s\n```\n\n"+
			"**Dirasakan**\n"+
			"%s\n\n"+
			"%s",
		g.Magnitude,
		g.Jam,
		g.Wilayah,
		g.Potensi,
		g.Lintang,
		g.Bujur,
		g.Kedalaman,
		g.Coordinates,
		g.Dirasakan,
		bmkgPortalURL,
	)

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name: "Gempa Bumi Terbaru (Major)",
		},
		Title:       g.Tanggal,
		URL:         bmkgPortalURL,
		Description: description,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: bmkgLogoURL,
		},
		Color: gempaEmbedColor,
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Data berasal dari bmkg",
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if g.Shakemap != "" {
		embed.Image = &discordgo.MessageEmbedImage{
			URL: bmkgStaticBase + g.Shakemap,
		}
	}

	return embed
}

var bmkgHTTPClient = &http.Client{Timeout: 10 * time.Second}

func fetchGempa(ctx context.Context) (*bmkgResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, bmkgGempaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "GopenkBot/1.0")

	resp, err := bmkgHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var res bmkgResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}
	return &res, nil
}
