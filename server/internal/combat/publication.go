package combat

import "nahuin/server/internal/world"

type PlayerPublication struct {
	Facts           world.PlayerRealtimeFacts
	PublishToSelf   bool
	PublishToPublic bool
}

func combatOutcome(
	dodged bool,
	blocked bool,
	killed bool,
	damage int,
) string {
	switch {
	case dodged:
		return "dodged"
	case blocked:
		return "blocked"
	case killed:
		return "killed"
	case damage > 0:
		return "hit"
	default:
		return "no_damage"
	}
}
