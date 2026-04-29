package config

import (
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Postgres PostgresConfig `yaml:"postgres"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	Redpanda RedpandaConfig `yaml:"redpanda"`
	NATS     NATSConfig     `yaml:"nats"`
	HTTP     HTTPConfig     `yaml:"http"`
}

type PostgresConfig struct {
	DSN string `yaml:"dsn"`
}

type KafkaConfig struct {
	Brokers          []string `yaml:"brokers"`
	GroupID          string   `yaml:"group_id"`
	TripHistoryTopic string   `yaml:"trip_history_topic"`
}

type RedpandaConfig struct {
	Brokers     []string `yaml:"brokers"`
	RewardTopic string   `yaml:"reward_topic"`
}

type NATSConfig struct {
	URL           string `yaml:"url"`
	QueueGroup    string `yaml:"queue_group"`
	TripSubject   string `yaml:"trip_subject"`
	RewardSubject string `yaml:"reward_subject"`
}

type HTTPConfig struct {
	Port string `yaml:"port"`
}

func LoadConfig() Config {
	file, err := os.ReadFile("config/config.yaml")
	if err != nil {
		log.Fatalf("failed to read config/config.yaml: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		log.Fatalf("failed to parse config/config.yaml: %v", err)
	}

	if v := os.Getenv("NATS_URL"); v != "" {
		cfg.NATS.URL = v
	}
	if v := os.Getenv("POSTGRES_DSN"); v != "" {
		cfg.Postgres.DSN = v
	}
	if v := os.Getenv("KAFKA_BROKERS"); v != "" {
		cfg.Kafka.Brokers = strings.Split(v, ",")
	}
	if v := os.Getenv("KAFKA_GROUP_ID"); v != "" {
		cfg.Kafka.GroupID = v
	}
	if v := os.Getenv("KAFKA_TRIP_TOPIC"); v != "" {
		cfg.Kafka.TripHistoryTopic = v
	}
	if v := os.Getenv("REDPANDA_BROKERS"); v != "" {
		cfg.Redpanda.Brokers = strings.Split(v, ",")
	}
	if v := os.Getenv("REDPANDA_REWARD_TOPIC"); v != "" {
		cfg.Redpanda.RewardTopic = v
	}
	if v := os.Getenv("HTTP_PORT"); v != "" {
		cfg.HTTP.Port = v
	}
	if v := os.Getenv("NATS_QUEUE_GROUP"); v != "" {
		cfg.NATS.QueueGroup = v
	}
	if v := os.Getenv("NATS_TRIP_SUBJECT"); v != "" {
		cfg.NATS.TripSubject = v
	}
	if v := os.Getenv("NATS_REWARD_SUBJECT"); v != "" {
		cfg.NATS.RewardSubject = v
	}

	if cfg.NATS.URL == "" {
		cfg.NATS.URL = "nats://localhost:4222"
	}
	if cfg.NATS.QueueGroup == "" {
		cfg.NATS.QueueGroup = "user-trip-history-group"
	}

	return cfg
}
