package discord

import (
	"kaki-tech/kt-prox-bot/config"
	"log"
	"os"
	"time"

	"github.com/bwmarrin/discordgo"
)

func pollProxmoxStatus(stop chan os.Signal) {
	pollIntervalStrInMs := config.GetVariable(config.ProxmoxPollingInterval)
	pollInterval, err := time.ParseDuration(pollIntervalStrInMs)

	if err != nil {
		log.Fatalf("Error while parsing polling interval: %v", err)
	}

	ticker := time.NewTicker(pollInterval)

	for {
		select {
		case <-stop:
			ticker.Stop()
			log.Println("Stopping polling")
			return
		case <-ticker.C:
			updateNodesStatus()
		}
	}
}

func updateNodesStatus() {
	nodes, err := proxmoxClient.GetStatus()

	if err != nil {
		log.Printf("Error while getting status: %v", err)
		return
	}

	for _, n := range nodes {
		existingMessage, ok := nodesMessages[n.Name]

		if !ok {
			log.Printf("Node %v not found in messages", n.Name)
			continue
		}

		// If the status is the same, we don't need to update the message
		if existingMessage.Node.Online == n.Online {
			continue
		}

		newMsg := getMessageForNode(n)

		edit := discordgo.NewMessageEdit(existingMessage.Message.ChannelID, existingMessage.Message.ID)
		edit.Components = &newMsg.Components
		edit.Embeds = &newMsg.Embeds
		updatedMsg, err := botSession.ChannelMessageEditComplex(edit)

		if err != nil {
			log.Printf("Error while updating message: %v", err)
			continue
		}

		nodesMessages[n.Name] = &NodeStatusWithMessage{Node: n, Message: updatedMsg}
	}
}
