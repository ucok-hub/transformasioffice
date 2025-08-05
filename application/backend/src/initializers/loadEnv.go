package initializers

import (
	"fmt"
	"sync"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	DBHost         string `mapstructure:"POSTGRES_HOST"`
	DBUserName     string `mapstructure:"POSTGRES_USER"`
	DBUserPassword string `mapstructure:"POSTGRES_PASSWORD"`
	DBName         string `mapstructure:"POSTGRES_DB"`
	DBSchema       string `mapstructure:"POSTGRES_DBSchema"`
	DBPort         string `mapstructure:"POSTGRES_PORT"`
	ServerPort     string `mapstructure:"PORT"`

	DBHost2         string `mapstructure:"POSTGRES_HOST2"`
	DBUserName2     string `mapstructure:"POSTGRES_USER2"`
	DBUserPassword2 string `mapstructure:"POSTGRES_PASSWORD2"`
	DBName2         string `mapstructure:"POSTGRES_DB2"`
	DBSchema2       string `mapstructure:"POSTGRES_DBSchema2"`
	DBPort2         string `mapstructure:"POSTGRES_PORT2"`

	Production bool `mapstructure:"PRODUCTION"`

	ClientOrigin string `mapstructure:"CLIENT_ORIGIN"`

	SecretKey              string        `mapstructure:"SECRET_KEY"`
	SecretKeyRefresh       string        `mapstructure:"SECRET_KEY_REFRESH"`
	AccessTokenPrivateKey  string        `mapstructure:"ACCESS_TOKEN_PRIVATE_KEY"`
	AccessTokenPublicKey   string        `mapstructure:"ACCESS_TOKEN_PUBLIC_KEY"`
	RefreshTokenPrivateKey string        `mapstructure:"REFRESH_TOKEN_PRIVATE_KEY"`
	RefreshTokenPublicKey  string        `mapstructure:"REFRESH_TOKEN_PUBLIC_KEY"`
	AccessTokenExpiresIn   time.Duration `mapstructure:"ACCESS_TOKEN_EXPIRED_IN"`
	RefreshTokenExpiresIn  time.Duration `mapstructure:"REFRESH_TOKEN_EXPIRED_IN"`
	AccessTokenMaxAge      int           `mapstructure:"ACCESS_TOKEN_MAXAGE"`
	RefreshTokenMaxAge     int           `mapstructure:"REFRESH_TOKEN_MAXAGE"`
}

var (
	config Config
	once   sync.Once
	err    error
)

func LoadConfig(path string) (Config, error) {
	once.Do(func() {
		viper.AddConfigPath(path)
		viper.SetConfigType("env")
		viper.SetConfigName("app")

		viper.AutomaticEnv()

		err = viper.ReadInConfig()
		if err != nil {
			err = fmt.Errorf("error reading config: %w", err)
			return
		}

		err = viper.Unmarshal(&config)
		if err != nil {
			err = fmt.Errorf("error unmarshalling config: %w", err)
		}
	})
	return config, err
}
