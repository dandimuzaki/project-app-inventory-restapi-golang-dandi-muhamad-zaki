package utils

import "github.com/spf13/viper"

type Configuration struct {
	AppName     string
	Port        string
	Debug       bool
	Limit       int
	Threshold int
	PathLogging string
	DB          DatabaseConfig
}

type DatabaseConfig struct {
	Name     string
	Username string
	Password string
	Host     string
	Port     string
	MaxConn  int32
}

func ReadConfiguration() (Configuration, error) {
	// Get config from .env file
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	// Set default config
	viper.SetDefault("APP_NAME", "Inventory API")
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DEBUG", "true")
	viper.SetDefault("LIMIT", 10)
	viper.SetDefault("THRESHOLD", 5)
	viper.SetDefault("PATH_LOGGING", "./logs/app-")
	viper.SetDefault("DATABASE_NAME", "db_name")
	viper.SetDefault("DATABASE_USERNAME", "db_user")
	viper.SetDefault("DATABASE_PASSWORD", "password")
	viper.SetDefault("DATABASE_HOST", "localhost")
	viper.SetDefault("DATABASE_PORT", 5432)
	viper.SetDefault("DATABASE_MAX_CONN", 20)

	err := viper.ReadInConfig()
	if err != nil {
		return Configuration{}, err
	}

	return Configuration{
		AppName:     viper.GetString("APP_NAME"),
		Port:        viper.GetString("PORT"),
		Debug:       viper.GetBool("DEBUG"),
		Limit:       viper.GetInt("LIMIT"),
		Threshold:       viper.GetInt("THRESHOLD"),
		PathLogging: viper.GetString("PATH_LOGGING"),
		DB: DatabaseConfig{
			Name:     viper.GetString("DATABASE_NAME"),
			Username: viper.GetString("DATABASE_USERNAME"),
			Password: viper.GetString("DATABASE_PASSWORD"),
			Host:     viper.GetString("DATABASE_HOST"),
			Port:     viper.GetString("DATABASE_PORT"),
			MaxConn:  viper.GetInt32("DATABASE_MAX_CONN"),
		},
	}, nil
}