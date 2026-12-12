package state

import (
	"sync"

	"github.com/JValtteri/qure/server/internal/state/model"
)

// DefaultTimeslotIncrementMinutes is the editor's timeslot gap until an
// administrator sets another one.
const DefaultTimeslotIncrementMinutes = 20

// settingsMu guards settings. It is a leaf lock: it may be taken while
// holding collection locks, but no other lock is taken while holding it.
var settingsMu sync.RWMutex

var settings = defaultSettings()

// defaultSettings seeds the settings on first boot, and for a DB file saved
// before settings existed.
func defaultSettings() model.SystemSettings {
	return model.SystemSettings{
		TimeslotIncrementMinutes:	DefaultTimeslotIncrementMinutes,
	}
}

// GetSettings returns a copy of the current system settings.
func GetSettings() model.SystemSettings {
	settingsMu.RLock()
	defer settingsMu.RUnlock()
	return settings
}

// UpdateSettings replaces the system settings. Callers validate the values
// first, and save the state afterwards so the change survives a crash.
func UpdateSettings(updated model.SystemSettings) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	settings = updated
}

// ResetSettings is a startup/test operation, not a request path.
func ResetSettings() {
	UpdateSettings(defaultSettings())
}
