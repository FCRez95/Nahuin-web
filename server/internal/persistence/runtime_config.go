package persistence

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type RuntimePersistenceConfig struct {
	AutosaveInterval    time.Duration
	MaxConcurrentSaves  int
	SaveTimeout         time.Duration
	SaveAndLeaveTimeout time.Duration
	MaxAttempts         int
	InitialBackoff      time.Duration
	MaxBackoff          time.Duration
	RecoveryCooldown    time.Duration
	MaxTrackedPlayers   int
}

func DefaultRuntimePersistenceConfig() RuntimePersistenceConfig {
	return RuntimePersistenceConfig{
		AutosaveInterval:    30 * time.Second,
		MaxConcurrentSaves:  4,
		SaveTimeout:         5 * time.Second,
		SaveAndLeaveTimeout: 25 * time.Second,
		MaxAttempts:         4,
		InitialBackoff:      250 * time.Millisecond,
		MaxBackoff:          2 * time.Second,
		RecoveryCooldown:    30 * time.Second,
		MaxTrackedPlayers:   4096,
	}
}

func RuntimePersistenceConfigFromEnv() (RuntimePersistenceConfig, error) {
	config := DefaultRuntimePersistenceConfig()
	var err error
	if config.AutosaveInterval, err = durationEnv("NAHUIN_PERSISTENCE_AUTOSAVE_INTERVAL", config.AutosaveInterval); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.MaxConcurrentSaves, err = integerEnv("NAHUIN_PERSISTENCE_MAX_CONCURRENT_SAVES", config.MaxConcurrentSaves); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.SaveTimeout, err = durationEnv("NAHUIN_PERSISTENCE_SAVE_TIMEOUT", config.SaveTimeout); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.SaveAndLeaveTimeout, err = durationEnv("NAHUIN_PERSISTENCE_SAVE_AND_LEAVE_TIMEOUT", config.SaveAndLeaveTimeout); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.MaxAttempts, err = integerEnv("NAHUIN_PERSISTENCE_MAX_ATTEMPTS", config.MaxAttempts); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.InitialBackoff, err = durationEnv("NAHUIN_PERSISTENCE_INITIAL_BACKOFF", config.InitialBackoff); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.MaxBackoff, err = durationEnv("NAHUIN_PERSISTENCE_MAX_BACKOFF", config.MaxBackoff); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.RecoveryCooldown, err = durationEnv("NAHUIN_PERSISTENCE_RECOVERY_COOLDOWN", config.RecoveryCooldown); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if config.MaxTrackedPlayers, err = integerEnv("NAHUIN_PERSISTENCE_MAX_TRACKED_PLAYERS", config.MaxTrackedPlayers); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	if err := validateRuntimePersistenceConfig(config); err != nil {
		return RuntimePersistenceConfig{}, err
	}
	return config, nil
}

func validateRuntimePersistenceConfig(config RuntimePersistenceConfig) error {
	if config.AutosaveInterval <= 0 ||
		config.SaveTimeout <= 0 ||
		config.SaveAndLeaveTimeout <= 0 ||
		config.InitialBackoff <= 0 ||
		config.MaxBackoff <= 0 ||
		config.RecoveryCooldown <= 0 {
		return errors.New("persistence durations must be positive")
	}
	if config.MaxConcurrentSaves <= 0 ||
		config.MaxAttempts <= 0 ||
		config.MaxTrackedPlayers <= 0 {
		return errors.New("persistence limits must be positive")
	}
	if config.MaxConcurrentSaves > config.MaxTrackedPlayers {
		return errors.New("max concurrent saves exceeds max tracked players")
	}
	if config.InitialBackoff > config.MaxBackoff {
		return errors.New("initial persistence backoff exceeds maximum")
	}
	return nil
}

func durationEnv(name string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

func integerEnv(name string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}
