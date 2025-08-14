package config

import (
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"

	"github.com/lmittmann/tint"
)

type delayedError struct {
	Message string
	Error   error
}

const (
	ImplementationInProcess = "inprocess"
	ImplementationHTTPPeer  = "httppeer"
	ImplementationFabric    = "fabric"
	MaxAllowedRetentionDays = 180
)

type HyperledgerConfig struct {
	Cert          string `koanf:"cert"`
	Key           string `koanf:"key"`
	TlsCert       string `koanf:"tlscert"`
	PeerHost      string `koanf:"peerhost"`
	PeerEndpoint  string `koanf:"peerendpoint"`
	ChaincodeName string `koanf:"chaincodename"`
	ChannelName   string `koanf:"channelname"`
	Msp           string `koanf:"msp"`
}

type Config struct {
	Meta struct {
		Version string `koanf:"version"`
	} `koanf:"meta"`
	Host struct {
		Address string `koanf:"address"`
		Port    int    `koanf:"port"`
	} `koanf:"host"`
	Api struct {
		Implementation string `koanf:"implementation"`
		Http           struct {
			Peers map[string]string `koanf:"peers"`
		} `koanf:"http"`
		Fabric HyperledgerConfig `koanf:"fabric"`
	} `koanf:"api"`
	Logging struct {
		Level string `koanf:"level"`
	} `koanf:"logging"`
	Tenacity struct {
		Id                  string `koanf:"id"`
		Name                string `koanf:"name"`
		AdminEmail          string `koanf:"adminemail"`
		RetentionPeriodDays int    `koanf:"retentionperioddays"`
	} `koanf:"tenacity"`
}

func getDefaultConfig(version string) Config {
	var cfg Config

	cfg.Meta.Version = version

	cfg.Host.Address = "127.0.0.1"
	cfg.Host.Port = 8080

	cfg.Api.Implementation = ImplementationInProcess
	cfg.Api.Http.Peers = make(map[string]string)

	cfg.Logging.Level = slog.LevelInfo.Level().String()

	cfg.Tenacity.RetentionPeriodDays = 90

	return cfg
}

func setupLogging(cfg Config) {
	var level slog.Level

	err := level.UnmarshalText([]byte(cfg.Logging.Level))

	if err != nil {
		level = slog.LevelInfo
	}

	slog.SetDefault(slog.New(
		tint.NewHandler(os.Stderr, &tint.Options{
			Level:      level,
			TimeFormat: time.RFC3339,
			AddSource:  level == slog.LevelDebug,
		}),
	))

	if err != nil {
		slog.Warn(
			"Failed to parse logging info",
			"level", cfg.Logging.Level,
			"error", err,
		)
	}
}

func Init(cfgFilePath string, version string) Config {
	var errors []delayedError

	envPrefix := "TENACITY_API_"
	separator := "."

	k := koanf.New(separator)

	defaultConfig := getDefaultConfig(version)

	k.Load(
		structs.Provider(defaultConfig, "koanf"),
		nil,
	)

	if cfgFilePath != "" {
		err := k.Load(
			file.Provider(cfgFilePath),
			json.Parser(),
		)
		if err != nil {
			errors = append(errors, delayedError{"Could not parse config file", err})
		}
	}

	err := k.Load(
		env.Provider(
			envPrefix,
			separator,
			func(s string) string {
				return strings.Replace(
					strings.ToLower(strings.TrimPrefix(s, envPrefix)),
					"_",
					separator,
					-1,
				)
			}),
		nil,
	)

	if err != nil {
		errors = append(errors, delayedError{"Could not load environment variables", err})
	}

	var cfg Config

	err = k.Unmarshal("", &cfg)

	if err != nil {
		errors = append(errors, delayedError{"Could not unmarshal config", err})
	}

	setupLogging(cfg)

	for _, e := range errors {
		slog.Warn(e.Message, "error", e.Error)
	}

	if cfg.Tenacity.RetentionPeriodDays > MaxAllowedRetentionDays {
		slog.Warn(
			"Retention days set to longer than allowed, changing to maxmimum (6 months)",
			"retentionPeriodDays", cfg.Tenacity.RetentionPeriodDays,
			"maxAllowed", MaxAllowedRetentionDays,
		)

		cfg.Tenacity.RetentionPeriodDays = MaxAllowedRetentionDays
	}

	return cfg
}
