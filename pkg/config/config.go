package config

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type Config struct {
	DBHost     string `mapstructure:"DB_HOST" validate:"required"`
	DBName     string `mapstructure:"DB_NAME" validate:"required"`
	DBUser     string `mapstructure:"DB_USER" validate:"required"`
	DBPort     string `mapstructure:"DB_PORT" validate:"required"`
	DBPassword string `mapstructure:"DB_PASSWORD" validate:"required"`
	AUTHTOKEN  string `mapstructure:"TWILIO_AUTHTOCKEN" validate:"required"`
	ACCOUNTSID string `mapstructure:"TWILIO_ACCOUNT_SID" validate:"required"`
	SERVICESID string `mapstructure:"TWILIO_SERVICES_ID" validate:"required"`

}

var envs = []string{
	"DB_HOST", "DB_NAME", "DB_USER", "DB_PORT", "DB_PASSWORD",
	"DB_AUTHTOKEN", "DB_ACCOUNTSID", "DB_SERVICESID",
}

func LoadConfig() (Config, error) {
	var config Config

	viper.AddConfigPath("./")
	viper.SetConfigFile(".env")

	if err := viper.ReadInConfig(); err != nil {
		return config, fmt.Errorf("failed to read config file: %v", err)
	}

	// Bind all environment variables
	for _, env := range envs {
		if err := viper.BindEnv(env); err != nil {
			return config, fmt.Errorf("failed to bind env var %s: %v", env, err)
		}
	}

	// Unmarshal config
	if err := viper.Unmarshal(&config); err != nil {
		return config, fmt.Errorf("failed to unmarshal config: %v", err)
	}

	// Validate config
	validate := validator.New()
	if err := validate.Struct(&config); err != nil {
		return config, fmt.Errorf("config validation failed: %v", err)
	}

	return config, nil
}
