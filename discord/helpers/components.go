package helpers

import (
	"fmt"
	"kaki-tech/kt-prox-bot/models"

	"github.com/bwmarrin/discordgo"
)

func GetComponentsForNode(n *models.KtNode) *discordgo.ActionsRow {
	return &discordgo.ActionsRow{
		Components: []discordgo.MessageComponent{
			discordgo.Button{
				Label:    "Start",
				CustomID: fmt.Sprintf("start_%v", n.Name),
				Style:    discordgo.SuccessButton,
				Disabled: n.Online,
			},
			discordgo.Button{
				Label:    "Stop",
				CustomID: fmt.Sprintf("stop_%v", n.Name),
				Style:    discordgo.DangerButton,
				Disabled: !n.Online,
			},
		},
	}
}
