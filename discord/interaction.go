package discord

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// When the user interact with the button
func onUserInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.Type {
	case discordgo.InteractionMessageComponent:
		customId := i.MessageComponentData().CustomID
		nodeName := strings.SplitAfterN(customId, "_", 2)[1]

		var err error
		switch {
		case strings.HasPrefix(customId, "start"):
			notifyInteractionState(s, i, fmt.Sprintf("Starting node %v...", nodeName))
			err = proxmoxClient.StartNode(nodeName)
		case strings.HasPrefix(customId, "stop"):
			notifyInteractionState(s, i, fmt.Sprintf("Stopping node %v...", nodeName))
			err = proxmoxClient.StopNode(nodeName)
		case customId == "reload_state":
			notifyInteractionState(s, i, "Reloading state of nodes...")
			cleanupMessages()
			addInitialState()
			err = nil
		default:
			err = fmt.Errorf("unknown interaction: %v", customId)
		}

		if err != nil {
			log.Printf("Error reacting to interaction %v: %v", customId, err)

			msg, respErr := s.ChannelMessageSendComplex(channelId, &discordgo.MessageSend{
				Content: "Error handling interaction. Please contact administrator.",
				Flags:   discordgo.MessageFlagsEphemeral,
			})

			if respErr != nil {
				log.Printf("Unable to send response to interaction: %v", respErr)
			} else {
				go func() {
					time.Sleep(5 * time.Second)
					s.ChannelMessageDelete(msg.ChannelID, msg.ID)
				}()
			}
		}
	}
}

func notifyInteractionState(s *discordgo.Session, i *discordgo.InteractionCreate, message string) {
	log.Printf("Handling interaction: %v", message)
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	})
}
