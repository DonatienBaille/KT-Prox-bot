package config

import (
	"log"

	"github.com/spf13/viper"
)

const ProxmoxApiToken = "KT_BOT_PROXMOX_TOKEN"
const ProxmoxUrl = "KT_PROX_PROXMOX_URL"
const ProxmoxPollingInterval = "KT_PROX_POLLING_INTERVAL"
const ProxmoxTrustCertificate = "KT_PROX_TRUST_CERTIFICATE"
const ProxmoxIgnoredNodes = "KT_PROX_IGNORED_NODES"

func configureProxmoxKeys(v *viper.Viper) {
	v.BindEnv(ProxmoxApiToken)
	v.BindEnv(ProxmoxUrl)
	v.BindEnv(ProxmoxPollingInterval)
	v.BindEnv(ProxmoxTrustCertificate)
	v.BindEnv(ProxmoxIgnoredNodes)
}

func addDefaultProxmoxValues(v *viper.Viper) {
	if !v.IsSet(ProxmoxApiToken) {
		log.Fatalf("The Proxmox Api Token must be define via environment variable: %v", ProxmoxApiToken)
	}
	if !v.IsSet(ProxmoxUrl) {
		log.Fatalf("The Proxmox Url must be define via environment variable: %v", ProxmoxUrl)
	}
	if !v.IsSet(ProxmoxTrustCertificate) {
		log.Printf("The certificate trust is not set, defaulting to false")
		v.Set(ProxmoxTrustCertificate, "false")
	}
	if !v.IsSet(ProxmoxPollingInterval) {
		log.Printf("The polling interval is not set, defaulting to 1s")
		v.Set(ProxmoxPollingInterval, "1s")
	}
	if !v.IsSet(ProxmoxIgnoredNodes) {
		log.Printf("The nodes filter is not set, defaulting to all nodes")
		v.Set(ProxmoxIgnoredNodes, "")
	}
}
