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

	defaultOrderedReserveEntries = 16
	defaultEphemeralMaxEntries   = 64
	defaultEphemeralMaxBytes     = 256 * 1024
	defaultEphemeralTTL          = 750 * time.Millisecond
	defaultStateBatchMaxEntries  = 64
	defaultOrderedWeight         = 2
	defaultStateWeight           = 2
	defaultEphemeralWeight       = 1
	defaultGlobalMaxEntries      = 8192
	defaultGlobalMaxBytes        = 64 * 1024 * 1024
	maxSchedulerCycleLength      = 64
)

const (
	envOutboxMaxEntries = "NAHUIN_WS_OUTBOX_MAX_ENTRIES"
	envOutboxMaxBytes   = "NAHUIN_WS_OUTBOX_MAX_BYTES"
	envMaxFrameBytes    = "NAHUIN_WS_MAX_FRAME_BYTES"
	envOutboxMaxAge     = "NAHUIN_WS_OUTBOX_MAX_AGE"
	envWriteTimeout     = "NAHUIN_WS_WRITE_TIMEOUT"

	envOrderedReserveEntries = "NAHUIN_WS_ORDERED_RESERVE_ENTRIES"
	envOrderedReserveBytes   = "NAHUIN_WS_ORDERED_RESERVE_BYTES"
	envEphemeralMaxEntries   = "NAHUIN_WS_EPHEMERAL_MAX_ENTRIES"
	envEphemeralMaxBytes     = "NAHUIN_WS_EPHEMERAL_MAX_BYTES"
	envEphemeralTTL          = "NAHUIN_WS_EPHEMERAL_TTL"
	envStateBatchMaxEntries  = "NAHUIN_WS_STATE_BATCH_MAX_ENTRIES"
	envOrderedWeight         = "NAHUIN_WS_ORDERED_WEIGHT"
	envStateWeight           = "NAHUIN_WS_STATE_WEIGHT"
	envEphemeralWeight       = "NAHUIN_WS_EPHEMERAL_WEIGHT"
	envGlobalMaxEntries      = "NAHUIN_WS_GLOBAL_MAX_ENTRIES"
	envGlobalMaxBytes        = "NAHUIN_WS_GLOBAL_MAX_BYTES"
)

var (
	ErrWriteTimeoutTooSmall       = errors.New("write timeout must be positive")
	ErrOrderedReserveInvalid      = errors.New("ordered delivery reserve is invalid")
	ErrEphemeralLimitInvalid      = errors.New("ephemeral delivery limit is invalid")
	ErrEphemeralTTLInvalid        = errors.New("ephemeral delivery TTL is invalid")
	ErrStateBatchLimitInvalid     = errors.New("state batch limit is invalid")
	ErrSchedulerWeightInvalid     = errors.New("delivery scheduler weight is invalid")
	ErrSchedulerCycleTooLarge     = errors.New("delivery scheduler cycle exceeds maximum")
	ErrGlobalDeliveryLimitInvalid = errors.New("global delivery limit is invalid")
)

type WriterConfig struct {
	WriteTimeout time.Duration
}

type SemanticDeliveryConfig struct {
	OrderedReserveEntries int
	OrderedReserveBytes   int
	EphemeralMaxEntries   int
	EphemeralMaxBytes     int
	EphemeralTTL          time.Duration
	StateBatchMaxEntries  int
	OrderedWeight         int
	StateWeight           int
	EphemeralWeight       int
	GlobalMaxEntries      int
	GlobalMaxBytes        int
}

type DeliveryConfig struct {
	Outbox   OutboxLimits
	Writer   WriterConfig
	Semantic SemanticDeliveryConfig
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
		Semantic: SemanticDeliveryConfig{
			OrderedReserveEntries: defaultOrderedReserveEntries,
			OrderedReserveBytes:   defaultMaxFrameBytes,
			EphemeralMaxEntries:   defaultEphemeralMaxEntries,
			EphemeralMaxBytes:     defaultEphemeralMaxBytes,
			EphemeralTTL:          defaultEphemeralTTL,
			StateBatchMaxEntries:  defaultStateBatchMaxEntries,
			OrderedWeight:         defaultOrderedWeight,
			StateWeight:           defaultStateWeight,
			EphemeralWeight:       defaultEphemeralWeight,
			GlobalMaxEntries:      defaultGlobalMaxEntries,
			GlobalMaxBytes:        defaultGlobalMaxBytes,
		},
	}
}

func validateDeliveryConfig(config DeliveryConfig) error {
	config = normalizeDeliveryConfig(config)

	if err := validateLimits(config.Outbox); err != nil {
		return fmt.Errorf("outbox limits: %w", err)
	}

	if config.Writer.WriteTimeout <= 0 {
		return ErrWriteTimeoutTooSmall
	}

	semantic := config.Semantic
	if semantic.OrderedReserveEntries < 0 ||
		semantic.OrderedReserveEntries >= config.Outbox.MaxEntries ||
		semantic.OrderedReserveBytes < 0 ||
		semantic.OrderedReserveBytes >= config.Outbox.MaxBytes {
		return ErrOrderedReserveInvalid
	}
	if semantic.EphemeralMaxEntries <= 0 ||
		semantic.EphemeralMaxEntries >
			config.Outbox.MaxEntries-semantic.OrderedReserveEntries ||
		semantic.EphemeralMaxBytes <= 0 ||
		semantic.EphemeralMaxBytes >
			config.Outbox.MaxBytes-semantic.OrderedReserveBytes {
		return ErrEphemeralLimitInvalid
	}
	if semantic.EphemeralTTL <= 0 ||
		semantic.EphemeralTTL > config.Outbox.MaxAge {
		return ErrEphemeralTTLInvalid
	}
	if semantic.StateBatchMaxEntries <= 0 ||
		semantic.StateBatchMaxEntries > config.Outbox.MaxEntries {
		return ErrStateBatchLimitInvalid
	}
	if semantic.OrderedWeight <= 0 ||
		semantic.StateWeight <= 0 ||
		semantic.EphemeralWeight <= 0 {
		return ErrSchedulerWeightInvalid
	}
	if semantic.OrderedWeight > maxSchedulerCycleLength ||
		semantic.StateWeight > maxSchedulerCycleLength ||
		semantic.EphemeralWeight > maxSchedulerCycleLength {
		return ErrSchedulerCycleTooLarge
	}
	weightSum := semantic.OrderedWeight + semantic.StateWeight
	if weightSum < semantic.OrderedWeight {
		return ErrSchedulerCycleTooLarge
	}
	weightSum += semantic.EphemeralWeight
	if weightSum < semantic.EphemeralWeight ||
		weightSum > maxSchedulerCycleLength {
		return ErrSchedulerCycleTooLarge
	}
	if semantic.GlobalMaxEntries < config.Outbox.MaxEntries ||
		semantic.GlobalMaxBytes < config.Outbox.MaxBytes {
		return ErrGlobalDeliveryLimitInvalid
	}

	return nil
}

func DeliveryConfigFromEnv() (DeliveryConfig, error) {
	config := DefaultDeliveryConfig()
	orderedReserveBytesConfigured := false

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

	// Legacy outbox overrides also resize the default semantic allowances.
	// Explicit semantic overrides below are then applied on top.
	config.Semantic = semanticDefaultsForOutbox(config.Outbox)

	integerOverrides := []struct {
		name   string
		target *int
	}{
		{envOrderedReserveEntries, &config.Semantic.OrderedReserveEntries},
		{envOrderedReserveBytes, &config.Semantic.OrderedReserveBytes},
		{envEphemeralMaxEntries, &config.Semantic.EphemeralMaxEntries},
		{envEphemeralMaxBytes, &config.Semantic.EphemeralMaxBytes},
		{envStateBatchMaxEntries, &config.Semantic.StateBatchMaxEntries},
		{envOrderedWeight, &config.Semantic.OrderedWeight},
		{envStateWeight, &config.Semantic.StateWeight},
		{envEphemeralWeight, &config.Semantic.EphemeralWeight},
		{envGlobalMaxEntries, &config.Semantic.GlobalMaxEntries},
		{envGlobalMaxBytes, &config.Semantic.GlobalMaxBytes},
	}
	for _, override := range integerOverrides {
		value, configured, err := positiveIntFromEnv(override.name)
		if err != nil {
			return DeliveryConfig{}, err
		}
		if configured {
			*override.target = value
			if override.name == envOrderedReserveBytes {
				orderedReserveBytesConfigured = true
			}
		}
	}
	if !orderedReserveBytesConfigured {
		config.Semantic.OrderedReserveBytes = config.Outbox.MaxFrameBytes
	}
	if value, configured, err := positiveDurationFromEnv(envEphemeralTTL); err != nil {
		return DeliveryConfig{}, err
	} else if configured {
		config.Semantic.EphemeralTTL = value
	}

	if err := validateDeliveryConfig(config); err != nil {
		return DeliveryConfig{}, fmt.Errorf("invalid delivery configuration: %w", err)
	}

	return config, nil
}

// normalizeDeliveryConfig preserves compatibility with tests and embedders
// that construct the pre-Stage-4 DeliveryConfig literal. A wholly zero
// semantic section means "use bounded defaults derived from these outbox
// limits"; partially configured semantic values remain strict.
func normalizeDeliveryConfig(config DeliveryConfig) DeliveryConfig {
	if config.Semantic != (SemanticDeliveryConfig{}) {
		return config
	}

	config.Semantic = semanticDefaultsForOutbox(config.Outbox)
	return config
}

func semanticDefaultsForOutbox(outbox OutboxLimits) SemanticDeliveryConfig {
	semantic := SemanticDeliveryConfig{
		OrderedReserveEntries: defaultOrderedReserveEntries,
		OrderedReserveBytes:   defaultMaxFrameBytes,
		EphemeralMaxEntries:   defaultEphemeralMaxEntries,
		EphemeralMaxBytes:     defaultEphemeralMaxBytes,
		EphemeralTTL:          defaultEphemeralTTL,
		StateBatchMaxEntries:  defaultStateBatchMaxEntries,
		OrderedWeight:         defaultOrderedWeight,
		StateWeight:           defaultStateWeight,
		EphemeralWeight:       defaultEphemeralWeight,
		GlobalMaxEntries:      defaultGlobalMaxEntries,
		GlobalMaxBytes:        defaultGlobalMaxBytes,
	}
	if outbox.MaxEntries <= 1 {
		semantic.OrderedReserveEntries = 0
	} else if semantic.OrderedReserveEntries >= outbox.MaxEntries {
		semantic.OrderedReserveEntries = outbox.MaxEntries - 1
	}
	if outbox.MaxBytes <= 1 {
		semantic.OrderedReserveBytes = 0
	} else {
		if outbox.MaxFrameBytes > 0 {
			semantic.OrderedReserveBytes = outbox.MaxFrameBytes
		}
		if semantic.OrderedReserveBytes >= outbox.MaxBytes {
			semantic.OrderedReserveBytes = outbox.MaxBytes - 1
		}
	}

	nonorderedEntries := outbox.MaxEntries -
		semantic.OrderedReserveEntries
	if semantic.EphemeralMaxEntries > nonorderedEntries {
		semantic.EphemeralMaxEntries = nonorderedEntries
	}
	nonorderedBytes := outbox.MaxBytes - semantic.OrderedReserveBytes
	if semantic.EphemeralMaxBytes > nonorderedBytes {
		semantic.EphemeralMaxBytes = nonorderedBytes
	}
	if semantic.StateBatchMaxEntries > outbox.MaxEntries {
		semantic.StateBatchMaxEntries = outbox.MaxEntries
	}
	if semantic.EphemeralTTL > outbox.MaxAge {
		semantic.EphemeralTTL = outbox.MaxAge
	}
	if semantic.GlobalMaxEntries < outbox.MaxEntries {
		semantic.GlobalMaxEntries = outbox.MaxEntries
	}
	if semantic.GlobalMaxBytes < outbox.MaxBytes {
		semantic.GlobalMaxBytes = outbox.MaxBytes
	}
	return semantic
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
