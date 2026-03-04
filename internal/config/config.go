package config

import (
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

const (
	defaultConfigPath = "config/config.yaml"
	envConfigPath     = "CONFIG_PATH"
)

type Config struct {
	HTTP     HTTPConfig     `yaml:"http"`
	Logger   LoggerConfig   `yaml:"logger"`
	Database DatabaseConfig `yaml:"database"`
	Archiver ArchiverConfig `yaml:"archiver"`
	Reminder ReminderConfig `yaml:"reminder"`
	Telegram TelegramConfig `yaml:"telegram"`
}

type HTTPConfig struct {
	Host string `yaml:"host" env:"HTTP_HOST" env-default:"0.0.0.0"`
	Port int    `yaml:"port" env:"HTTP_PORT" env-default:"8080"`

	Timeout struct {
		Server time.Duration `yaml:"server" env-default:"5s"`
		Write  time.Duration `yaml:"write"  env-default:"5s"`
		Read   time.Duration `yaml:"read"   env-default:"5s"`
		Idle   time.Duration `yaml:"idle"   env-default:"30s"`
	} `yaml:"timeout"`
}

func (h *HTTPConfig) Addr() string {
	return net.JoinHostPort(h.Host, strconv.Itoa(h.Port))
}

type LoggerConfig struct {
	Level      string `yaml:"level"       env:"LOG_LEVEL"       env-default:"info"`
	Format     string `yaml:"format"      env:"LOG_FORMAT"      env-default:"json"`
	BufferSize int    `yaml:"buffer_size" env:"LOG_BUFFER_SIZE" env-default:"1024"`
}

type DatabaseConfig struct {
	Host         string `yaml:"host"           env:"DB_HOST"           env-default:"localhost"`
	Port         int    `yaml:"port"           env:"DB_PORT"           env-default:"5432"`
	User         string `yaml:"user"           env:"DB_USER"           env-default:"calendar"`
	Password     string `yaml:"password"       env:"DB_PASSWORD"       env-default:"calendar_secret"`
	Name         string `yaml:"name"           env:"DB_NAME"           env-default:"calendar_db"`
	SSLMode      string `yaml:"sslmode"        env:"DB_SSLMODE"        env-default:"disable"`
	MaxOpenConns int    `yaml:"max_open_conns" env:"DB_MAX_OPEN_CONNS" env-default:"10"`
	MaxIdleConns int    `yaml:"max_idle_conns" env:"DB_MAX_IDLE_CONNS" env-default:"5"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

// String - пароль замаскирован
func (d DatabaseConfig) String() string {
	return fmt.Sprintf(
		"postgres://%s:***@%s:%d/%s?sslmode=%s",
		d.User, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

type ArchiverConfig struct {
	Interval  time.Duration `yaml:"interval"   env:"ARCHIVER_INTERVAL"   env-default:"5m"`
	RetainAge time.Duration `yaml:"retain_age" env:"ARCHIVER_RETAIN_AGE" env-default:"720h"`
}

type ReminderConfig struct {
	Interval   time.Duration `yaml:"interval"    env:"REMINDER_INTERVAL"    env-default:"10s"`
}

type TelegramConfig struct {
	BotToken string `yaml:"bot_token" env:"TELEGRAM_BOT_TOKEN" env-default:""`
}

func MustLoad() *Config {
	_ = godotenv.Load()

	cfg, err := load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	return cfg
}

func load() (*Config, error) {
	path := getConfigPath()

	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("config file error: %w", err)
	}

	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return &cfg, nil
}

func getConfigPath() string {
	if path := os.Getenv(envConfigPath); path != "" {
		return path
	}
	return defaultConfigPath
}
