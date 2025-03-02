# KT Prox Bot

KT Prox Bot (Kitty Prox Bot) is a little Discord Bot to manage Proxmox Cluster Nodes directly from Discord. It was developed to allow my friends to restart nodes while I was away.

KT Prox Bot allows starting and stopping of proxmox cluster nodes.

## Dependencies

The main dependencies are:

- [DiscordGo](https://github.com/bwmarrin/discordgo): Used to communicate with Discord API. Thanks bwmarrin.
- [Viper](https://github.com/spf13/viper): Used for configuration of environment variables.
- [lo](https://github.com/samber/lo): Used for slice manipulation.

There are also some other packages from the Go community. See go.mod for the full list.

## Get started

You can pull the image directly [from Docker Hub](https://hub.docker.com/r/donatienbaille/ktproxbot) or build it yourself and host it where you prefer.

### Discord Bot

The creation of the Discord bot is not described here. There is already a lot of documentation on the web. I recommend following [this guide](https://discordjs.guide/preparations/setting-up-a-bot-application.html#creating-your-bot).

Required permissions:

- "Send messages"
- "Manage messages"

### Proxmox

For this bot to works, you have to run a Proxmox Cluster.

Communication with Proxmox is done with [Proxmox Web Api](https://pve.proxmox.com/pve-docs/api-viewer/index.html).

### Configuration

This image rely on environment variables for configuration:

| Environment variable      | Default value | Description                                                                                                                              |
| ------------------------- | ------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| KT_PROX_GUILD_ID          |               | ID of the Discord server to send messages                                                                                                |
| KT_PROX_CHANNEL_ID        |               | ID of the channel to send container statuses                                                                                             |
| KT_PROX_BOT_DISCORD_TOKEN |               | Discord Bot Token (from developer portal) prefixed by "Bot " (more details [here](https://pkg.go.dev/github.com/bwmarrin/discordgo#New)) |
| KT_PROX_PROXMOX_URL       |               | URL of Proxmox Cluster Api (without /api2/json)                                                                                          |
| KT_BOT_PROXMOX_TOKEN      |               | API Token configured for Proxmox                                                                                                         |
| KT_PROX_POLLING_INTERVAL  | "1s"          | Proxmox polling interval. Must be defined according to [Go ParseDuration](https://pkg.go.dev/time#ParseDuration)                         |
| KT_PROX_TRUST_CERTIFICATE | "false"       | "false" to verify TLS certificate of Proxmox, "true" to skip verification and trust all certificates                                     |
| KT_PROX_IGNORED_NODES     | ""            | A list of comma separated nodes names to ignore                                                                                          |

Guild ID and Channel ID can be obtained by using developer mode in Discord (Settings -> Advanced -> Developer mode). After that, you can right click on a server or a channel and copy the ID.

## Getting help

If you have questions, concerns, bug reports, etc, please file an issue in this repository's Issue Tracker.

## Getting involved

This project can have some bugs. Feel free to create issues with logs et steps to reproduce or create a pull request.

There are currently no planned developments (maybe use Proxmox WebHook), but don't hesitate to contact me if you have any use cases by creating an issue!

If you want to add some features, feel free to pull request.
