package discord

import (
	"log"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
)

// When the bot is ready
func onSessionReady(s *discordgo.Session, r *discordgo.Ready) {
	log.Printf("Bot is up and running for version %v!", r.Version)
	cleanupMessages()
	addInitialState()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go pollProxmoxStatus(stop)
}
