package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gopenk/internal/commands"
	"gopenk/internal/core"
	"gopenk/internal/responds"
)

func main() {
	// WIB
	time.Local = time.FixedZone("WIB", 7*60*60)

	cfg, err := core.LoadConfig()
	if err != nil {
		log.Fatalf("gagal load config: %v", err)
	}

	bot, err := core.NewBot(cfg, commands.Handle, responds.Handle)
	if err != nil {
		log.Fatalf("eror: %v", err)
	}

	bot.RegisterSlashCommands(commands.SlashCommands, commands.HandleInteraction)

	if err := bot.Start(); err != nil {
		log.Fatalf("eror start start: %v", err)
	}
	defer func() {
		if err := bot.Stop(); err != nil {
			log.Printf("eror session: %v", err)
		}
	}()

	log.Println("bot online")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
}
