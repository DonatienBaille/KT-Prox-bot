package main

import (
	"crypto/tls"
	"kaki-tech/kt-prox-bot/config"
	"kaki-tech/kt-prox-bot/discord"
	"log"
	"net/http"
	"os"
	"os/signal"
)

func main() {
	config.ConfigureEnvironmentVariables()

	if config.GetVariable(config.ProxmoxTrustCertificate) == "true" {
		log.Println("Disabling certificate verification")
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	go discord.StartBot()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	log.Println("Exiting application...")
	discord.StopBot()
	log.Println("Goodbye!")
}
