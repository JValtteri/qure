package middleware

import (
	"errors"
	"fmt"

	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
)

// StaffSignup signs the calling staff member or admin up as staff for an event.
func StaffSignup(rq EventRequest) StaffResponse {
	return changeStaffSignup(rq, true)
}

// StaffCancel cancels the calling staff member's or admin's staff sign-up.
func StaffCancel(rq EventRequest) StaffResponse {
	return changeStaffSignup(rq, false)
}

func changeStaffSignup(rq EventRequest, signUp bool) StaffResponse {
	client, err := state.ResumeSession(rq.SessionKey, rq.Fingerprint)
	if err != nil || client == nil || !client.IsStaff() {
		return StaffResponse{Error: "Authentication failed", ErrorCode: errcode.AuthFailed}
	}
	staff, err := state.StaffSignup(rq.EventID, client.Id, signUp)
	if err != nil {
		code := errcode.ServerError
		switch {
		case errors.Is(err, state.ErrEventNotFound):
			code = errcode.EventNotFound
		case errors.Is(err, state.ErrStaffFull):
			code = errcode.StaffFull
		}
		return StaffResponse{
			Staff:			staff,
			StaffSignedUp:	!signUp,
			Error:			fmt.Sprintf("Error changing staff sign-up: %v", err),
			ErrorCode:		code,
		}
	}
	return StaffResponse{Success: true, Staff: staff, StaffSignedUp: signUp}
}
