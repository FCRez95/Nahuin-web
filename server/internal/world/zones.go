package world

const (
	ZoneRookGuard1 = "rookguard_zone1"
)

func IsOnlinePlayerZone(zoneID string) bool {
	return zoneID != ZoneRookGuard1
}
