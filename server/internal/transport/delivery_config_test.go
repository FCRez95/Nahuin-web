package transport

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDefaultDeliveryConfig(t *testing.T) {
	got := DefaultDeliveryConfig()
	want := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    256,
			MaxBytes:      2 * 1024 * 1024,
			MaxFrameBytes: 1 * 1024 * 1024,
			MaxAge:        2 * time.Second,
		},
		Writer: WriterConfig{
			WriteTimeout: 2 * time.Second,
		},
		Semantic: SemanticDeliveryConfig{
			OrderedReserveEntries: 16,
			OrderedReserveBytes:   1 * 1024 * 1024,
			EphemeralMaxEntries:   64,
			EphemeralMaxBytes:     256 * 1024,
			EphemeralTTL:          750 * time.Millisecond,
			StateBatchMaxEntries:  64,
			OrderedWeight:         2,
			StateWeight:           2,
			EphemeralWeight:       1,
			GlobalMaxEntries:      8192,
			GlobalMaxBytes:        64 * 1024 * 1024,
		},
	}

	if got != want {
		t.Fatalf("DefaultDeliveryConfig() = %#v, want %#v", got, want)
	}
	if err := validateDeliveryConfig(got); err != nil {
		t.Fatalf("default configuration is invalid: %v", err)
	}
}

func TestDeliveryConfigFromEnvUsesDefaultsWhenUnset(t *testing.T) {
	clearDeliveryConfigEnvironment(t)

	got, err := DeliveryConfigFromEnv()
	if err != nil {
		t.Fatalf("DeliveryConfigFromEnv() returned error: %v", err)
	}
	want := DefaultDeliveryConfig()
	if got != want {
		t.Fatalf("DeliveryConfigFromEnv() = %#v, want defaults %#v", got, want)
	}
}

func TestDeliveryConfigFromEnvAppliesEveryOverride(t *testing.T) {
	clearDeliveryConfigEnvironment(t)
	t.Setenv(envOutboxMaxEntries, "12")
	t.Setenv(envOutboxMaxBytes, "4096")
	t.Setenv(envMaxFrameBytes, "1024")
	t.Setenv(envOutboxMaxAge, "750ms")
	t.Setenv(envWriteTimeout, "3s")

	got, err := DeliveryConfigFromEnv()
	if err != nil {
		t.Fatalf("DeliveryConfigFromEnv() returned error: %v", err)
	}
	want := DeliveryConfig{
		Outbox: OutboxLimits{
			MaxEntries:    12,
			MaxBytes:      4096,
			MaxFrameBytes: 1024,
			MaxAge:        750 * time.Millisecond,
		},
		Writer: WriterConfig{
			WriteTimeout: 3 * time.Second,
		},
	}
	want.Semantic = semanticDefaultsForOutbox(want.Outbox)
	if got != want {
		t.Fatalf("DeliveryConfigFromEnv() = %#v, want %#v", got, want)
	}
}

func TestDeliveryConfigFromEnvTrimsWhitespace(t *testing.T) {
	clearDeliveryConfigEnvironment(t)
	t.Setenv(envOutboxMaxEntries, " 17 ")
	t.Setenv(envOutboxMaxAge, " 1250ms ")
	t.Setenv(envWriteTimeout, " 4s ")

	got, err := DeliveryConfigFromEnv()
	if err != nil {
		t.Fatalf("DeliveryConfigFromEnv() returned error: %v", err)
	}
	if got.Outbox.MaxEntries != 17 {
		t.Fatalf("MaxEntries = %d, want 17", got.Outbox.MaxEntries)
	}
	if got.Outbox.MaxAge != 1250*time.Millisecond {
		t.Fatalf("MaxAge = %v, want 1.25s", got.Outbox.MaxAge)
	}
	if got.Writer.WriteTimeout != 4*time.Second {
		t.Fatalf("WriteTimeout = %v, want 4s", got.Writer.WriteTimeout)
	}
}

func TestDeliveryConfigFromEnvRejectsInvalidIntegerOverrides(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		value string
	}{
		{
			name:  "configured empty value",
			env:   envOutboxMaxEntries,
			value: "",
		},
		{
			name:  "malformed value",
			env:   envOutboxMaxBytes,
			value: "many",
		},
		{
			name:  "zero value",
			env:   envMaxFrameBytes,
			value: "0",
		},
		{
			name:  "negative value",
			env:   envOutboxMaxEntries,
			value: "-1",
		},
		{
			name:  "overflowing value",
			env:   envOutboxMaxBytes,
			value: "999999999999999999999999999999999999",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			clearDeliveryConfigEnvironment(t)
			t.Setenv(test.env, test.value)

			got, err := DeliveryConfigFromEnv()
			if err == nil {
				t.Fatalf("DeliveryConfigFromEnv() = %#v, want error", got)
			}
			if got != (DeliveryConfig{}) {
				t.Fatalf("DeliveryConfigFromEnv() = %#v after error, want zero value", got)
			}
			if !strings.Contains(err.Error(), test.env) {
				t.Fatalf("error = %q, want environment name %q", err, test.env)
			}
		})
	}
}

func TestDeliveryConfigFromEnvRejectsInvalidDurationOverrides(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		value string
	}{
		{
			name:  "configured empty value",
			env:   envOutboxMaxAge,
			value: "",
		},
		{
			name:  "malformed value",
			env:   envWriteTimeout,
			value: "eventually",
		},
		{
			name:  "zero value",
			env:   envOutboxMaxAge,
			value: "0s",
		},
		{
			name:  "negative value",
			env:   envWriteTimeout,
			value: "-1s",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			clearDeliveryConfigEnvironment(t)
			t.Setenv(test.env, test.value)

			got, err := DeliveryConfigFromEnv()
			if err == nil {
				t.Fatalf("DeliveryConfigFromEnv() = %#v, want error", got)
			}
			if got != (DeliveryConfig{}) {
				t.Fatalf("DeliveryConfigFromEnv() = %#v after error, want zero value", got)
			}
			if !strings.Contains(err.Error(), test.env) {
				t.Fatalf("error = %q, want environment name %q", err, test.env)
			}
		})
	}
}

func TestDeliveryConfigFromEnvRejectsInconsistentOutboxLimits(t *testing.T) {
	clearDeliveryConfigEnvironment(t)
	t.Setenv(envOutboxMaxBytes, "1024")
	t.Setenv(envMaxFrameBytes, "2048")

	got, err := DeliveryConfigFromEnv()
	if !errors.Is(err, ErrMaxFrameBytesTooBig) {
		t.Fatalf("DeliveryConfigFromEnv() error = %v, want ErrMaxFrameBytesTooBig", err)
	}
	if got != (DeliveryConfig{}) {
		t.Fatalf("DeliveryConfigFromEnv() = %#v after error, want zero value", got)
	}
}

func TestValidateDeliveryConfig(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*DeliveryConfig)
		wantErr error
	}{
		{
			name: "valid defaults",
		},
		{
			name: "invalid outbox entries",
			change: func(config *DeliveryConfig) {
				config.Outbox.MaxEntries = 0
			},
			wantErr: ErrMaxEntriesTooSmall,
		},
		{
			name: "invalid outbox bytes",
			change: func(config *DeliveryConfig) {
				config.Outbox.MaxBytes = 0
			},
			wantErr: ErrMaxBytesTooSmall,
		},
		{
			name: "invalid frame bytes",
			change: func(config *DeliveryConfig) {
				config.Outbox.MaxFrameBytes = 0
			},
			wantErr: ErrMaxFrameBytesTooSmall,
		},
		{
			name: "frame bytes exceed outbox bytes",
			change: func(config *DeliveryConfig) {
				config.Outbox.MaxFrameBytes = config.Outbox.MaxBytes + 1
			},
			wantErr: ErrMaxFrameBytesTooBig,
		},
		{
			name: "invalid maximum age",
			change: func(config *DeliveryConfig) {
				config.Outbox.MaxAge = 0
			},
			wantErr: ErrMaxAgeTooSmall,
		},
		{
			name: "zero write timeout",
			change: func(config *DeliveryConfig) {
				config.Writer.WriteTimeout = 0
			},
			wantErr: ErrWriteTimeoutTooSmall,
		},
		{
			name: "negative write timeout",
			change: func(config *DeliveryConfig) {
				config.Writer.WriteTimeout = -time.Second
			},
			wantErr: ErrWriteTimeoutTooSmall,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			config := DefaultDeliveryConfig()
			if test.change != nil {
				test.change(&config)
			}

			err := validateDeliveryConfig(config)
			if test.wantErr == nil {
				if err != nil {
					t.Fatalf("validateDeliveryConfig() returned error: %v", err)
				}
				return
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("validateDeliveryConfig() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func clearDeliveryConfigEnvironment(t *testing.T) {
	t.Helper()

	names := []string{
		envOutboxMaxEntries,
		envOutboxMaxBytes,
		envMaxFrameBytes,
		envOutboxMaxAge,
		envWriteTimeout,
		envOrderedReserveEntries,
		envOrderedReserveBytes,
		envEphemeralMaxEntries,
		envEphemeralMaxBytes,
		envEphemeralTTL,
		envStateBatchMaxEntries,
		envOrderedWeight,
		envStateWeight,
		envEphemeralWeight,
		envGlobalMaxEntries,
		envGlobalMaxBytes,
	}

	for _, currentName := range names {
		name := currentName
		previousValue, wasSet := os.LookupEnv(name)
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %v", name, err)
		}

		t.Cleanup(func() {
			if wasSet {
				if err := os.Setenv(name, previousValue); err != nil {
					t.Errorf("restore %s: %v", name, err)
				}
				return
			}

			if err := os.Unsetenv(name); err != nil {
				t.Errorf("unset %s during cleanup: %v", name, err)
			}
		})
	}
}
