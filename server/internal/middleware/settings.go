package middleware

import (
	"fmt"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// Range caps for the system settings.
const (
	minTimeslotIncrementMinutes = 1
	maxTimeslotIncrementMinutes = 720
	minRetentionSeconds         = 0
	maxRetentionSeconds         = 365 * 24 * 60 * 60
	minSeatLimit                = 0 // 0 = unlimited
	maxSeatLimit                = 10000
)

// Validate caps the settings an administrator may store.
func (r *SettingsUpdateRequest) Validate(path string) FieldErrors {
	fields := FieldErrors{}
	checkRange(fields, "TimeslotIncrementMinutes", r.TimeslotIncrementMinutes,
		minTimeslotIncrementMinutes, maxTimeslotIncrementMinutes)
	if r.RetentionSeconds != nil {
		checkRange(fields, "RetentionSeconds", *r.RetentionSeconds,
			minRetentionSeconds, maxRetentionSeconds)
	}
	if r.MaxSeatsPerUser != nil {
		checkRange(fields, "MaxSeatsPerUser", *r.MaxSeatsPerUser, minSeatLimit, maxSeatLimit)
	}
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
	updated := state.ModifySettings(func(stored *model.SystemSettings) {
		stored.TimeslotIncrementMinutes = rq.TimeslotIncrementMinutes
		if rq.RetentionSeconds != nil { // Absent keeps the stored retention
			stored.RetentionSeconds = utils.Epoch(*rq.RetentionSeconds)
		}
		if rq.MaxSeatsPerUser != nil { // Absent keeps the stored seat limit
			stored.MaxSeatsPerUser = *rq.MaxSeatsPerUser
		}
	})
	state.SaveAndWait(c.GetConfig().DB_FILE_NAME)
	return systemSettingsResponse(updated)
}

// GetPublicSettings returns the settings every visitor may read, such as
// the event editor's timeslot increment. It needs no session.
func GetPublicSettings(rq AuthenticateRequest) PublicSettingsResponse {
	current := state.GetSettings()
	return PublicSettingsResponse{
		TimeslotIncrementMinutes: current.TimeslotIncrementMinutes,
		MaxSeatsPerUser:          current.MaxSeatsPerUser,
	}
}

func systemSettingsResponse(current model.SystemSettings) SystemSettingsResponse {
	return SystemSettingsResponse{
		RetentionSeconds:         int(current.RetentionSeconds),
		TimeslotIncrementMinutes: current.TimeslotIncrementMinutes,
		MaxSeatsPerUser:          current.MaxSeatsPerUser,
	}
}
