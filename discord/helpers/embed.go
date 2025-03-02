package helpers

import (
	"kaki-tech/kt-prox-bot/discord/colors"
	"kaki-tech/kt-prox-bot/models"

	"github.com/bwmarrin/discordgo"
)

func GetEmbedForNode(n *models.KtNode) *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{
		Title: n.Name,
		Color: func() int {
			switch n.Online {
			case true:
				return colors.Green
			default:
				return colors.Red
			}
		}(),
		Fields: []*discordgo.MessageEmbedField{
			{
				Name: "Online",
				Value: func() string {
					if n.Online {
						return "Yes"
					}
					return "No"
				}(),
			},
		},
	}
}
