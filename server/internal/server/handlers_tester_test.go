package server

import (
	"fmt"
	"bytes"
	"regexp"
	"strings"
	"net/http"
	"net/http/httptest"

	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
)


func testGetEvents() (string, error) {
	data := TestData[ware.UniversalRequest] {
		handler: getEvents,
		expected: TExpected{
            status: http.StatusOK,
			body: `null`,
        },
		request: TRequest[ware.UniversalRequest] {
			rtype: "GET",
			path: "/api/events",
			body: ware.UniversalRequest{},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("getEvents(): %v", err)
	}
	return key, nil
}

func testGetEvent(eventID crypt.ID) (string, error) {
	data := TestData[ware.EventRequest] {
		handler: getEvent,
		expected: TExpected{
            status: http.StatusOK,
			body: `{"ID":"","Name":"","ShortDescription":"","LongDescription":"","Draft":false,"DtStart":0,"DtEnd":0,"StaffSlots":0,"Staff":0,"Timeslots":null,"StaffSignedUp":false}`,
        },
		request: TRequest[ware.EventRequest] {
			rtype: "POST",
			path: "/api/event",
			body: ware.EventRequest{
				EventID: eventID,
			},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("getEvent(): %v", err)
	}
	return key, nil
}

func testRegisterUser(name string) (string, error) {
	data := TestData[ware.RegisterRequest] {
		handler: registerUser,
		expected: TExpected{
            status: http.StatusOK,
			body: `{"SessionKey":"<key>","Role":"guest","Error":""}`,
        },
		request: TRequest[ware.RegisterRequest] {
			rtype: "POST",
			path: "/api/user/register",
			body: ware.RegisterRequest{User: name, Password: "password", HashPrint: crypt.Hash("0.0.0.0")},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("registerUser(): %v", err)
	}
	return key, nil
}

func testRegisterDuplicateUser(name string) (string, error) {
	data := TestData[ware.RegisterRequest] {
		handler: registerUser,
		expected: TExpected{
            status: http.StatusOK,
			body: `{"SessionKey":"<key>","Role":"","Error":"error creating client: error: client email not unique","ErrorCode":"email_taken"}`,
        },
		request: TRequest[ware.RegisterRequest] {
			rtype: "POST",
			path: "/api/user/register",
			body: ware.RegisterRequest{User: name, Password: "password", HashPrint: crypt.Hash("0.0.0.0")},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("registerUser(): %v", err)
	}
	return key, nil
}

func testResumeSession(sessionKey crypt.Key) (string, error) {
		data := TestData[ware.AuthenticateRequest] {
		handler: authenticateSession,
		expected: TExpected{
            status: http.StatusOK,
			body: `{"User":"","Authenticated":false,"Role":"","SessionKey":"<key>","Error":""}`,
        },
		request: TRequest[ware.AuthenticateRequest] {
			rtype: "POST",
			path: "/api/session/auth",
			body: ware.AuthenticateRequest{SessionKey: sessionKey, Fingerprint: "0.0.0.0"},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("authenticateSession(): %v", err)
	}
	return key, nil
}

func testLoginUser(name string, password crypt.Key) (string, error) {
	data := TestData[ware.LoginRequest] {
		handler: loginUser,
		expected: TExpected{
			status: http.StatusOK,
			body: fmt.Sprintf(`{"User":"%s","Authenticated":true,"Role":"guest","SessionKey":"<key>","Error":""}`, name),
		},
		request: TRequest[ware.LoginRequest] {
			rtype: "POST",
			path: "/api/user/login",
			body: ware.LoginRequest{User: name, Password: password, HashPrint: crypt.GenerateHash("0.0.0.0")},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("loginUser(): %v", err)
	}
	return key, nil
}

func testChangePassword(user string, newPassword crypt.Key, sessionKey crypt.Key) (string, error) {
	data := TestData[ware.PasswordChangeRequest] {
		handler: changePassword,
		expected: TExpected{
			status: http.StatusOK,
			body:   `{"Success":true,"SessionKey":"<key>","Error":""}`,
		},
		request: TRequest[ware.PasswordChangeRequest] {
			rtype: "POST",
			path: "/api/user/register",
			body: ware.PasswordChangeRequest{
					User:			user,
					SessionKey:		sessionKey,
					Fingerprint:	"",
					HashPrint:		crypt.Hash("0.0.0.0"),
					Password:		"password",
					NewPassword:	newPassword,
			},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("changePassword(): %v", err)
	}
	return key, nil
}

func testLogoutUser(sessionKey crypt.Key) (string, error) {
	data := TestData[ware.AuthenticateRequest] {
		handler: logoutUser,
		expected: TExpected{
			status: http.StatusOK,
			body: `{"User":"","Authenticated":false,"Role":"","SessionKey":"<key>","Error":""}`,
		},
		request: TRequest[ware.AuthenticateRequest] {
			rtype: "POST",
			path: "/api/user/logout",
			body: ware.AuthenticateRequest{SessionKey: sessionKey, Fingerprint: "0.0.0.0"},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("loginUser(): %v", err)
	}
	return key, nil
}

func testLoginAdmin(name string) (string, error) {
	data := TestData[ware.LoginRequest] {
		handler: loginUser,
		expected: TExpected{
            status: http.StatusOK,
			body: `{"User":"test-admin","Authenticated":true,"Role":"admin","SessionKey":"<key>","Error":""}`,
        },
		request: TRequest[ware.LoginRequest] {
			rtype: "POST",
			path: "/api/user/login",
			body: ware.LoginRequest{User: name, Password: crypt.Key("adminpasswordexample"), HashPrint: crypt.GenerateHash("0.0.0.0")},
		},
	}
	key, err := eventTester(data, "SessionKey")
	if err != nil {
		return key, fmt.Errorf("loginUser(): %v", err)
	}
	return key, nil
}

func testMakeEvent(sessionKey string) (string, error) {
	event := state.EventFromJson(testjson.EventJson)
	event.Timeslots[utils.Epoch(1100)] = model.Timeslot{Size: 10}
	data := TestData[ware.EventManipulationRequest] {
		handler: createEvent,
		expected: TExpected{
            status: http.StatusOK,
			body: `{"EventID":"<key>","Error":""}`,
        },
		request: TRequest[ware.EventManipulationRequest] {
			rtype: "POST",
			path: "/api/admin/create",
			body: ware.EventManipulationRequest{
				SessionKey:	crypt.Key(sessionKey),
				Fingerprint: "0.0.0.0",
				Event: event,
			},
		},
	}
	key, err := eventTester(data, "EventID")
	if err != nil {
		return key, fmt.Errorf("createEvent(): %v", err)
	}
	return key, nil
}

func testReserve(sessionKey string, name string, size int, eventID crypt.ID) (string, error) {
	data := TestData[ware.ReserveRequest] {
		handler: makeReservation,
		expected: TExpected{
			status: http.StatusOK,
			body: fmt.Sprintf(`{"Id":"<key>","EventID":"%v","ClientID":"<key>","Size":%v,"Confirmed":%v,"Timeslot":1100,"Expiration":4700,"Error":"","Event":{"ID":"<key>","Name":"Test event","DtStart":1735675270,"DtEnd":1735687830},"Session":"<key>"}`, eventID, size, size),
		},
		request: TRequest[ware.ReserveRequest] {
			rtype: "POST",
			path: "/api/user/reserve",
			body: ware.ReserveRequest{
				SessionKey:		crypt.Key(sessionKey),
				User:			name,
				Fingerprint:	"0.0.0.0",
				HashPrint:		crypt.Hash(""),
				Size:			size,
				EventID:		eventID,
				Timeslot:		utils.Epoch(1100),
			},
		},
	}
	id, err := eventTester(data, "Id", "ClientID", "ID", "Session")
	if err != nil {
		return id, fmt.Errorf("makeReservation(): %v", err)
	}
	return id, nil
}

func testAmendReserve(reservationID crypt.ID, sessionKey string, name string, size int, eventID crypt.ID) (string, error) {
	data := TestData[ware.ReserveRequest] {
		handler: editReservation,
		expected: TExpected{
			status: http.StatusOK,
			body: fmt.Sprintf(`{"Id":"%v","EventID":"%v","ClientID":"<key>","Size":%v,"Confirmed":%v,"Timeslot":1100,"Expiration":4700,"Error":"","Event":{"ID":"<key>","Name":"Test event","DtStart":1735675270,"DtEnd":1735687830},"Session":"<key>"}`, reservationID, eventID, size, size),
		},
		request: TRequest[ware.ReserveRequest] {
			rtype: "POST",
			path: "/api/user/amend",
			body: ware.ReserveRequest{
				Id:				reservationID,
				SessionKey:		crypt.Key(sessionKey),
				User:			name,
				Fingerprint:	"0.0.0.0",
				HashPrint:		crypt.Hash(""),
				Size:			size,
				EventID:		eventID,
				Timeslot:		utils.Epoch(1100),
			},
		},
	}
	client, err := eventTester(data, "ClientID", "ID", "Session")
	if err != nil {
		return client, fmt.Errorf("editReservation(): %v", err)
	}
	return client, nil
}

func testCancelReserve(reservationID crypt.ID, sessionKey string, name string, eventID crypt.ID) (string, error) {
	data := TestData[ware.ReserveRequest] {
		handler: cancelReservation,
		expected: TExpected{
			status: http.StatusOK,
			body: fmt.Sprintf(`{"Id":"%v","EventID":"%v","ClientID":"<key>","Size":0,"Confirmed":0,"Timeslot":1100,"Expiration":4700,"Error":"","Event":{"ID":"<key>","Name":"Test event","DtStart":1735675270,"DtEnd":1735687830},"Session":"<key>"}`, reservationID, eventID),
		},
		request: TRequest[ware.ReserveRequest] {
			rtype: "POST",
			path: "/api/user/cancel",
			body: ware.ReserveRequest{
				Id:				reservationID,
				SessionKey:		crypt.Key(sessionKey),
				User:			name,
				Fingerprint:	"0.0.0.0",
				HashPrint:		crypt.Hash(""),
				Size:			0,
				EventID:		eventID,
				Timeslot:		utils.Epoch(1100),
			},
		},
	}
	client, err := eventTester(data, "ClientID", "ID", "Session")
	if err != nil {
		return client, fmt.Errorf("cancelReservation(): %v", err)
	}
	return client, nil
}

func testUserReservations(sessionKey crypt.Key, eventID crypt.ID, size int) (string, error) {
	data := TestData[ware.UserReservationsRequest] {
		handler: userReservations,
		expected: TExpected{
            status: http.StatusOK,
			body: fmt.Sprintf(`[{"Id":"<key>","EventID":"%v","ClientID":"<key>","Size":%v,"Confirmed":%v,"Timeslot":1100,"Expiration":4700,"Error":"","Event":{"ID":"<key>","Name":"Test event","DtStart":1735675270,"DtEnd":1735687830},"Session":"<key>"}]`, eventID, size, size),
        },
		request: TRequest[ware.UserReservationsRequest] {
			rtype: "POST",
			path: "/api/res/login",
			body: ware.UserReservationsRequest{SessionKey: sessionKey},
		},
	}
	key, err := eventTester(data, "ClientID", "Id", "ID", "Session")
	if err != nil {
		return key, fmt.Errorf("userReservations(): %v", err)
	}
	return key, nil
}


func eventTester[R ware.Request](d TestData[R], keyName ...string) (string, error) {
	requestBodyWriter := makeWriter(d.request.body)
	req, err := http.NewRequest(d.request.rtype, d.request.path, requestBodyWriter)
	if err != nil {
		return "", fmt.Errorf("%v", err)
	}
	rr := httptest.NewRecorder()
	d.handler(rr, req)
	if status := rr.Code; status != d.expected.status {
		return "", fmt.Errorf("handler returned wrong status code:\n got:  %v\n want: %v",
			status, d.expected.status)
	}
	sessionKey := extractRandom(rr.Body.String(), keyName[0])
	strippedBody := stripRandom(rr.Body.String(), keyName)
	if strippedBody != d.expected.body {
		return "", fmt.Errorf("handler returned unexpected body:\n got:  %v\n want: %v",
			strippedBody, d.expected.body)
	}
	return sessionKey, nil
}

type TestData [R ware.Request]struct {
	handler func(http.ResponseWriter, *http.Request)
	expected TExpected
	request TRequest[R]
}

type TExpected struct {
	status	int
	body	string
}

type TRequest [R ware.Request]struct {
	rtype string
	path string
	body R
}

func makeWriter [R ware.Request](r R) *bytes.Buffer {
	strJson := utils.UnloadJSON(r)
	if strJson == "{}" {
		a := bytes.NewBufferString("")
		fmt.Printf("%v", a)
		return a
	}
	return bytes.NewBufferString(strJson)
}

func extractRandom(input string, keyName string) string {
	// Replaces the random session key with "<key>"
	regexpSpell := fmt.Sprintf(`("%s"\s*:\s*")[^"]*(")`, keyName)
	re := regexp.MustCompile(regexpSpell)
	key := re.FindString(input)
	key = strings.Replace(key, fmt.Sprintf(`"%s":`, keyName), "", 1)
	key = strings.ReplaceAll(key, `"`, "")
	return key
}

func stripRandom(str string, keyNames []string) string {
	// Replaces the random session key with "<key>"
	for _, key := range(keyNames) {
		regexpSpell := fmt.Sprintf(`("%s"\s*:\s*")[^"]*(")`, key)
		re := regexp.MustCompile(regexpSpell)
		str = re.ReplaceAllString(str, fmt.Sprintf(`"%s":"<key>"`, key))
	}
	return str
}

func deterministicKeyGenerator(keyType *crypt.Key, length int) (crypt.Key, error) {
	return crypt.Key("adminpasswordexample"), nil
}
