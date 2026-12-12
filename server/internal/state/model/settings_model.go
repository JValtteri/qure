package model

import "github.com/JValtteri/qure/server/internal/utils"

// SystemSettings are the operational settings an administrator can change at
// runtime. They are state, persisted with the rest of the database, unlike
// the frozen startup config (see docs/adr/0001-runtime-system-settings.md).
type SystemSettings struct {
	RetentionSeconds         utils.Epoch // How long past its start a reservation, and past its end an event, is kept
	TimeslotIncrementMinutes int         // Default gap between timeslots in the event editor
	MaxSeatsPerUser          int         // Most seats one user may hold at once; 0 = unlimited
}
