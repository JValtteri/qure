package middleware

import (
	"fmt"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
)

// Range caps for the system settings.
const (
	minTimeslotIncrementMinutes = 1
	maxTimeslotIncrementMinutes = 720
)

// Validate caps the settings an administrator may store.
func (r *SettingsUpdateRequest) Validate(path string) FieldErrors {
	fields := FieldErrors{}
	checkRange(fields, "TimeslotIncrementMinutes", r.TimeslotIncrementMinutes,
		minTimeslotIncrementMinutes, maxTimeslotIncrementMinutes)
	return fields
}

// GetSystemSettings returns every system setting to a full administrator.
func GetSystemSettings(rq AuthenticateRequest) SystemSettingsResponse {
	authorized, err := adminAuthority(rq.SessionKey, rq.Fingerprint)
	if !authorized {
		return SystemSettingsResponse{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.AuthFailed}
	}
	return systemSettingsResponse(state.GetSettings())
}

// UpdateSystemSettings stores validated settings from a full administrator
// and saves the state, so the change survives a crash.
func UpdateSystemSettings(rq SettingsUpdateRequest) SystemSettingsResponse {
	authorized, err := adminAuthority(rq.SessionKey, rq.Fingerprint)
	if !authorized {
		return SystemSettingsResponse{Error: fmt.Sprintf("%v", err), ErrorCode: errcode.AuthFailed}
	}
	state.UpdateSettings(model.SystemSettings{
		TimeslotIncrementMinutes:	rq.TimeslotIncrementMinutes,
	})
	state.Save(c.GetConfig().DB_FILE_NAME)
	return systemSettingsResponse(state.GetSettings())
}

// GetPublicSettings returns the settings every visitor may read, such as
// the event editor's timeslot increment. It needs no session.
func GetPublicSettings(rq AuthenticateRequest) PublicSettingsResponse {
	current := state.GetSettings()
	return PublicSettingsResponse{
		TimeslotIncrementMinutes:	current.TimeslotIncrementMinutes,
	}
}

func systemSettingsResponse(current model.SystemSettings) SystemSettingsResponse {
	return SystemSettingsResponse{
		TimeslotIncrementMinutes:	current.TimeslotIncrementMinutes,
	}
}
