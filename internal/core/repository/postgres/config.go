package repositorypostgres

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	User      string        `envconfig:"USER" required:"true"`
	Password  string        `envconfig:"PASSWORD" required:"true"`
	Host      string        `envconfig:"HOST" required:"true"`
	Port      string        `envconfig:"PORT" required:"true" default:"5432"`
	DB        string        `envconfig:"DB" required:"true"`
	OpTimeout time.Duration `envconfig:"TIMEOUT" required:"true"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("POSTGRES", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get pgxpool config: %w", err)
		panic(err)
	}

	return config
}
