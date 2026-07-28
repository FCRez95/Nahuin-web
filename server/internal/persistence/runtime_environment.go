package persistence

import (
	"errors"
	"os"
	"strings"

	"nahuin/server/internal/content"
)

type RuntimeEnvironmentMode string

const (
	RuntimeEnvironmentDevelopment RuntimeEnvironmentMode = "development"
	RuntimeEnvironmentPersistent  RuntimeEnvironmentMode = "persistent"
)

type RuntimeEnvironment struct {
	Mode   RuntimeEnvironmentMode
	Loader *SupabaseCharacterStore
	Store  *SupabaseRuntimeCharacterSaver
}

func RuntimeEnvironmentFromEnv(items *content.ItemRegistry) (RuntimeEnvironment, error) {
	baseURL := firstNonEmptyEnv("SUPABASE_URL", "VITE_SUPABASE_URL")
	anonKey := firstNonEmptyEnv("SUPABASE_ANON_KEY", "VITE_SUPABASE_ANON_KEY")
	serviceRoleKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))

	configured := 0
	for _, value := range []string{baseURL, anonKey, serviceRoleKey} {
		if value != "" {
			configured++
		}
	}
	if configured == 0 {
		return RuntimeEnvironment{Mode: RuntimeEnvironmentDevelopment}, nil
	}
	if configured != 3 {
		return RuntimeEnvironment{}, errors.New(
			"persistent gameplay requires SUPABASE_URL, SUPABASE_ANON_KEY, and SUPABASE_SERVICE_ROLE_KEY together",
		)
	}
	return RuntimeEnvironment{
		Mode:   RuntimeEnvironmentPersistent,
		Loader: NewSupabaseCharacterStore(baseURL, anonKey),
		Store:  NewSupabaseRuntimeCharacterSaver(baseURL, serviceRoleKey, items),
	}, nil
}
