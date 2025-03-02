package discord

import (
	"kaki-tech/kt-prox-bot/discord/helpers"
	"kaki-tech/kt-prox-bot/models"
	"log"

	"github.com/bwmarrin/discordgo"
)

type NodeStatusWithMessage struct {
	Node    *models.KtNode
	Message *discordgo.Message
}

var nodesMessages = make(map[string]*NodeStatusWithMessage)

func addInitialState() {
	nodes, err := proxmoxClient.GetStatus()

	if err != nil {
		log.Fatalf("Unable to get initial state: %v", err)
	}

	for _, c := range nodes {
		msg, err := botSession.ChannelMessageSendComplex(channelId, getMessageForNode(c))

		if err != nil {
			log.Fatalf("Unable to create initial messages: %v", err)
		}

		nodesMessages[c.Name] = &NodeStatusWithMessage{Node: c, Message: msg}
	}

	// botSession.ChannelMessageSendComplex(channelId, &discordgo.MessageSend{
	// 	Components: []discordgo.MessageComponent{
	// 		&discordgo.ActionsRow{
	// 			Components: []discordgo.MessageComponent{
	// 				discordgo.Button{
	// 					Label:    "Reload states",
	// 					CustomID: "reload_state",
	// 					Style:    discordgo.SuccessButton,
	// 				},
	// 			},
	// 		},
	// 	},
	// })
}

func getMessageForNode(node *models.KtNode) *discordgo.MessageSend {
	return &discordgo.MessageSend{
		Embeds: []*discordgo.MessageEmbed{helpers.GetEmbedForNode(node)},
		Components: []discordgo.MessageComponent{
			helpers.GetComponentsForNode(node),
		},
	}
}
