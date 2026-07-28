package persistence

type RuntimePersistenceMetrics struct {
	// Gauges are recomputed when a snapshot is requested.
	DirtyPlayers                  int64 `json:"dirtyPlayers"`
	PendingSnapshots              int64 `json:"pendingSnapshots"`
	ActiveSaves                   int64 `json:"activeSaves"`
	OldestDirtyAgeMilliseconds    int64 `json:"oldestDirtyAgeMilliseconds"`
	TerminalReservations          int64 `json:"terminalReservations"`
	ShutdownDirtyPlayersRemaining int64 `json:"shutdownDirtyPlayersRemaining"`

	// Counters are cumulative for the lifetime of the coordinator.
	SaveAttempts                    int64 `json:"saveAttempts"`
	SuccessfulSaves                 int64 `json:"successfulSaves"`
	Retries                         int64 `json:"retries"`
	CoalescedSnapshots              int64 `json:"coalescedSnapshots"`
	TransientFailures               int64 `json:"transientFailures"`
	PermanentFailures               int64 `json:"permanentFailures"`
	SnapshotConflicts               int64 `json:"snapshotConflicts"`
	OnlineConflictDisconnects       int64 `json:"onlineConflictDisconnects"`
	LifecycleInvariantFailures      int64 `json:"lifecycleInvariantFailures"`
	StaleSnapshotsIgnored           int64 `json:"staleSnapshotsIgnored"`
	SaveAndLeaveTimeouts            int64 `json:"saveAndLeaveTimeouts"`
	TrackedPlayerCapacityRejections int64 `json:"trackedPlayerCapacityRejections"`
}
