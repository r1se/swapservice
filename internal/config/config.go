package config

import (
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
	"log"
)

const defaultConfigFilename = "config.yml"

// Paths to search files in, on order of priority, latest takes precedence
var configPaths = []string{"/usr/local/etc/", "./configs/"}

// Config struct with field name
type Config struct {
	LogFile  string `yaml:"log_file"  env:"LOG_FILE" env-default:"swapservice.log"`
	LogLevel string `yaml:"log_level"  env:"LOG_LEVEL" env-default:"info"`

	PgSQLHost     string `yaml:"pgsql_host" env:"PGSQL_HOSTNAME" env-default:"localhost"`
	PgSQLPort     string `yaml:"pgsql_port" env:"PGSQL_PORT" env-default:"5432"`
	PgSQLDB       string `yaml:"pgsql_db" env:"PGSQL_DB_NAME" env-default:"swapservice"`
	PgSQLLogin    string `yaml:"pgsql_login" env:"PGSQL_USERNAME" env-default:"root"`
	PgSQLPassword string `yaml:"pgsql_password" env:"PGSQL_PASSWORD" env-default:"password"`

	RedisHost     string `yaml:"redis_host" env:"REDIS_HOSTNAME" env-default:"localhost"`
	RedisPort     int    `yaml:"redis_port" env:"REDIS_PORT" env-default:"6379"`
	RedisUsername string `yaml:"redis_username" env:"REDIS_USERNAME" env-default:""`
	RedisPassword string `yaml:"redis_password" env:"REDIS_PASSWORD" env-default:""`

	RESTApiHost string `yaml:"rest_host" env:"REST_HOST" env-default:"0.0.0.0"`
	RESTApiPort int    `yaml:"rest_port" env:"REST_PORT" env-default:"11000"`

	GRPCApiHost string `yaml:"grpc_host" env:"GRPC_HOST" env-default:"0.0.0.0"`
	GRPCApiPort int    `yaml:"grpc_port" env:"GRPC_PORT" env-default:"10000"`

	PingFrequency   int `yaml:"ping_frequency" env:"PING_FREQUENCY"  env-default:"100000"`
	StreamBodyLimit int `yaml:"stream_body_limit" env:"STREAM_BODY_LIMIT" env-default:"100000"`

	NatsHost     string `yaml:"nats_hostname" env:"NATS_HOSTNAME" env-default:"0.0.0.0"`
	NatsPort     string `yaml:"nats_port" env:"NATS_PORT" env-default:"4222"`
	NatsUser     string `yaml:"nats_username" env:"NATS_USERNAME" env-default:"nats"`
	NatsPassword string `yaml:"nats_password" env:"NATS_PASSWORD" env-default:"nats"`

	DeduplicationTimeInMS int `yaml:"msg_dedtm" env:"MSG_DEDTM" env-default:"500"`
}

func ReadConfig() *Config {
	var conf Config

	for _, file := range getConfigFiles() {
		err := cleanenv.ReadConfig(file, &conf)
		if err != nil {
			log.Println("Can't read config from file %v", err)
		}
	}

	err := cleanenv.ReadEnv(&conf)
	if err != nil {
		log.Println("Can't read config from ENV %v", err)
	}
	return &conf
}

func getConfigFiles() []string {
	files := make([]string, 0)
	for _, path := range configPaths {
		files = append(
			files,
			fmt.Sprintf("%s%s", path, defaultConfigFilename))
	}
	return files
}
