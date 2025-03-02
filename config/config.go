package config

import (
	"github.com/spf13/viper"
)

var v *viper.Viper

// Apply default configuration for environment variables
func ConfigureEnvironmentVariables() {
	v = viper.New()
	v.AddConfigPath(".")
	v.SetConfigName(".env")
	v.SetConfigType("env")

	err := v.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			panic(err)
		}
	}

	configureDiscordKeys(v)
	configureProxmoxKeys(v)

	v.AutomaticEnv()

	addDefaultDiscordValues(v)
	addDefaultProxmoxValues(v)
}

func GetVariable(name string) string {
	return v.GetString(name)
}
