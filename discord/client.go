package discord

import (
	"kaki-tech/kt-prox-bot/config"
	"kaki-tech/kt-prox-bot/proxmox"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var botSession *discordgo.Session
var channelId string
var proxmoxClient proxmox.ProxmoxClient

func StartBot() {
	var err error

	apiToken := config.GetVariable(config.DiscordApiToken)
	channelId = config.GetVariable(config.DiscordChannelId)

	if !strings.HasPrefix(apiToken, "Bot ") {
		log.Fatalf("Discord Bot Token must be prefixed by 'Bot '. Value read: %v", apiToken)
	}

	proxmoxToken := config.GetVariable(config.ProxmoxApiToken)
	proxmoxUrl := config.GetVariable(config.ProxmoxUrl)

	proxmoxClient = proxmox.ProxmoxClient{ApiUrl: proxmoxUrl, Token: proxmoxToken}

	botSession, err = discordgo.New(apiToken)

	if err != nil {
		log.Panicf("Unable to connect to Discord %v", err)
	}

	botSession.AddHandler(onSessionReady)
	botSession.AddHandler(onUserInteraction)

	err = botSession.Open()
	if err != nil {
		log.Fatalf("Cannot open the session: %v", err)
	}
}

func StopBot() {
	cleanupMessages()
	botSession.Close()
	log.Println("Bot stopped gracefully")
}

func handleErr(err error, context string) {
	if err != nil {
		log.Fatalf("Error occured while %v: %v", context, err)
	}
}
