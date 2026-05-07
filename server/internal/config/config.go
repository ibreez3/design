package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Port      string
	DBURL     string
	JWTSecret string
	AI        AIConfig
	SMS       SMSConfig
	Storage   StorageConfig
}

type AIConfig struct {
	Chat ChatAIConfig
	Image ImageAIConfig
}

type ChatAIConfig struct {
	Provider string
	APIKey   string
	Model    string
	BaseURL  string
}

type ImageAIConfig struct {
	Provider string
	APIKey   string
	Model    string
	BaseURL  string
}

type SMSConfig struct {
	Provider string
	APIKey   string
	SignName string
	Template string
}

type StorageConfig struct {
	Type string
	Path string
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")

	viper.SetDefault("port", "8080")
	viper.SetDefault("storage.type", "local")
	viper.SetDefault("storage.path", "./uploads")

	_ = viper.BindEnv("port", "SERVER_PORT")
	_ = viper.BindEnv("db_url", "DATABASE_URL")
	_ = viper.BindEnv("jwt_secret", "JWT_SECRET")
	_ = viper.BindEnv("ai.api_key", "AI_API_KEY")
	_ = viper.BindEnv("ai.base_url", "AI_BASE_URL")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	return &Config{
		Port:      viper.GetString("port"),
		DBURL:     viper.GetString("db_url"),
		JWTSecret: viper.GetString("jwt_secret"),
		AI: AIConfig{
			Chat: ChatAIConfig{
				Provider: viper.GetString("ai.chat.provider"),
				APIKey:   viper.GetString("ai.chat.api_key"),
				Model:    viper.GetString("ai.chat.model"),
				BaseURL:  viper.GetString("ai.chat.base_url"),
			},
			Image: ImageAIConfig{
				Provider: viper.GetString("ai.image.provider"),
				APIKey:   viper.GetString("ai.image.api_key"),
				Model:    viper.GetString("ai.image.model"),
				BaseURL:  viper.GetString("ai.image.base_url"),
			},
		},
		SMS: SMSConfig{
			Provider: viper.GetString("sms.provider"),
			APIKey:   viper.GetString("sms.api_key"),
			SignName: viper.GetString("sms.sign_name"),
			Template: viper.GetString("sms.template"),
		},
		Storage: StorageConfig{
			Type: viper.GetString("storage.type"),
			Path: viper.GetString("storage.path"),
		},
	}, nil
}
