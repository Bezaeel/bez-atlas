package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	GEMINI_API_KEY string `mapstructure:"GEMINI_API_KEY"`
	OPENAI_API_KEY string `mapstructure:"OPENAI_API_KEY"`
}

func LoadConfig() (config Config, err error) {
	viper.AddConfigPath("../../.")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
