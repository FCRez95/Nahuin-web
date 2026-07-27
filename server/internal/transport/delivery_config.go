package transport

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultOutboxMaxEntries = 256
	defaultOutboxMaxBytes   = 2 * 1024 * 1024
	defaultMaxFrameBytes    = 1 * 1024 * 1024
	defaultOutboxMaxAge     = 2 * time.Second
	defaultWriteTimeout     = 2 * time.Second
)

const (
	envOutboxMaxEntries = "NAHUIN_WS_OUTBOX_MAX_ENTRIES"
	envOutboxMaxBytes   = "NAHUIN_WS_OUTBOX_MAX_BYTES"
	envMaxFrameBytes    = "NAHUIN_WS_MAX_FRAME_BYTES"
	envOutboxMaxAge     = "NAHUIN_WS_OUTBOX_MAX_AGE"
	envWriteTimeout     = "NAHUIN_WS_WRITE_TIMEOUT"
)

var ErrWriteTimeoutTooSmall = errors.New("write timeout must be positive")

type WriterConfig struct {
	WriteTimeout time.Duration
}

type DeliveryConfig struct {
	Outbox OutboxLimits
	Writer WriterConfig
}

func DefaultDeliveryConfig() DeliveryConfig {
	return DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    defaultOutboxMaxEntries,
			MaxBytes:      defaultOutboxMaxBytes,
			MaxFrameBytes: defaultMaxFrameBytes,
			MaxAge:        defaultOutboxMaxAge,
		},
		Writer: WriterConfig{
			WriteTimeout: defaultWriteTimeout,
		},
	}
}

func validateDeliveryConfig(config DeliveryConfig) error {
	if err := validateLimits(config.Outbox); err != nil {
		return fmt.Errorf("outbox limits: %w", err)
	}

	if config.Writer.WriteTimeout <= 0 {
		return ErrWriteTimeoutTooSmall
	}

	return nil
}

func DeliveryConfigFromEnv() (DeliveryConfig, error) {
	config := DefaultDeliveryConfig()

	if value, configured, err := positiveIntFromEnv(envOutboxMaxEntries); err != nil {
		return DeliveryConfig{}, err
	} else if configured {
		config.Outbox.MaxEntries = value
	}

	if value, configured, err := positiveIntFromEnv(envOutboxMaxBytes); err != nil {
		return DeliveryConfig{}, err
	} else if configured {
		config.Outbox.MaxBytes = value
	}

	if value, configured, err := positiveIntFromEnv(envMaxFrameBytes); err != nil {
		return DeliveryConfig{}, err
	} else if configured {
		config.Outbox.MaxFrameBytes = value
	}

	if value, configured, err := positiveDurationFromEnv(envOutboxMaxAge); err != nil {
		return DeliveryConfig{}, err
	} else if configured {
		config.Outbox.MaxAge = value
	}

	if value, configured, err := positiveDurationFromEnv(envWriteTimeout); err != nil {
		return DeliveryConfig{}, err
	} else if configured {
		config.Writer.WriteTimeout = value
	}

	if err := validateDeliveryConfig(config); err != nil {
		return DeliveryConfig{}, fmt.Errorf("invalid delivery configuration: %w", err)
	}

	return config, nil
}

func positiveIntFromEnv(name string) (int, bool, error) {
	raw, configured := os.LookupEnv(name)
	if !configured {
		return 0, false, nil
	}

	value := strings.TrimSpace(raw)
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, true, fmt.Errorf(
			"%s must be a positive base-10 integer, got %q: %w",
			name,
			raw,
			err,
		)
	}

	if parsed <= 0 {
		return 0, true, fmt.Errorf(
			"%s must be positive, got %q",
			name,
			raw,
		)
	}

	return parsed, true, nil
}

func positiveDurationFromEnv(name string) (time.Duration, bool, error) {
	raw, configured := os.LookupEnv(name)
	if !configured {
		return 0, false, nil
	}

	value := strings.TrimSpace(raw)
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, true, fmt.Errorf(
			"%s must be a valid positive duration, got %q: %w",
			name,
			raw,
			err,
		)
	}

	if parsed <= 0 {
		return 0, true, fmt.Errorf(
			"%s must be positive, got %q",
			name,
			raw,
		)
	}

	return parsed, true, nil
}
