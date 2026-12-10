package server

import (
	"io"
	"fmt"
	"log"
	"net"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"net/http"
	"unicode/utf8"
	"encoding/json"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/utils"
	ware "github.com/JValtteri/qure/server/internal/middleware"
)

func sendJsonResponse[O any](w http.ResponseWriter, event O) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%v", utils.UnloadJSON(event))
}

func sanitize(input string) string {
	var result strings.Builder
	for i := 0; i < len(input); {
		r, size := utf8.DecodeRuneInString(input[i:])
		if unicode.IsSpace(r) || unicode.IsLetter(r) || unicode.IsDigit(r) || r=='-' {
			result.WriteRune(r)
			i += size
		} else {
			i++
		}
	}
	return strings.ToLower(result.String())
}

// invalidRequestResponse is the 400 contract for rejected request bodies.
type invalidRequestResponse struct {
	Error		string
	ErrorCode	string
	Fields		ware.FieldErrors
}

// badRequestError carries a safe reason for logs and the per-field errors
// returned to the client. It never carries raw request content.
type badRequestError struct {
	reason	string
	fields	ware.FieldErrors
}

func (e *badRequestError) Error() string {
	return e.reason
}

// knownRequestFields lists the request field names accepted by the decode
// gate. Decoder type errors are mapped back to these PascalCase names.
var knownRequestFields = []string{
	"User", "Password", "NewPassword", "IsAdmin", "EventID", "Size",
	"Timeslot", "Event", "Id", "Role", "Fingerprint", "HashPrint",
	"SessionKey", "ID", "Name", "ShortDescription", "LongDescription",
	"Draft", "DtStart", "DtEnd", "StaffSlots", "Staff", "Timeslots",
}

// loadRequestBody strictly decodes the request body into the endpoint's own
// request type, so fields that endpoint does not accept are rejected.
// Trailing data is rejected, and decode errors are returned instead of
// silently producing a zero-value request.
func loadRequestBody [R ware.Request](request *http.Request, obj R, body bodyPolicy) (R, error) {
	defer close(request.Body)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&obj); err != nil {
		if errors.Is(err, io.EOF) {
			if body == optionalBody {
				return obj, nil
			}
			return obj, newRequestDecodeError(err, "empty body")
		}
		return obj, newRequestDecodeError(err, "")
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return obj, &badRequestError{
				reason:	"trailing data",
				fields:	ware.FieldErrors{},
			}
		}
		return obj, newRequestDecodeError(err, "")
	}
	return obj, nil
}

func newRequestDecodeError(err error, fallbackReason string) *badRequestError {
	fields := ware.FieldErrors{}
	reason := fallbackReason
	var maxBytesErr *http.MaxBytesError
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &maxBytesErr):
		reason = "request body too large"
	case errors.As(err, &typeErr):
		reason = "invalid field type"
		if field := canonicalRequestField(typeErr.Field); field != "" {
			fields[field] = "invalid value"
		}
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		reason = "malformed json"
	case strings.HasPrefix(err.Error(), unknownFieldPrefix):
		reason = "unknown field"
		if field := unknownFieldName(err.Error()); field != "" {
			fields[field] = "unknown field"
		}
	case reason == "":
		reason = "invalid json"
	}
	return &badRequestError{reason: reason, fields: fields}
}

const unknownFieldPrefix = "json: unknown field "

// unknownFieldName extracts the offending name from the decoder's unknown
// field error. Known names are canonicalised; others are echoed capped.
func unknownFieldName(message string) string {
	name, err := strconv.Unquote(strings.TrimPrefix(message, unknownFieldPrefix))
	if err != nil {
		return ""
	}
	if field := canonicalRequestField(name); field != "" {
		return field
	}
	return truncateRunes(name, maxEchoedRunes)
}

// maxEchoedRunes caps attacker-controlled values written to logs or echoed
// back, so a rejection cannot produce attacker-sized output.
const maxEchoedRunes = 64

func truncateRunes(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	return string([]rune(value)[:max]) + "..."
}

func canonicalRequestField(decoded string) string {
	if index := strings.LastIndex(decoded, "."); index >= 0 {
		decoded = decoded[index+1:]
	}
	for _, field := range knownRequestFields {
		if decoded == field {
			return field
		}
	}
	for _, field := range knownRequestFields {
		if strings.EqualFold(decoded, field) {
			return field
		}
	}
	return ""
}

// requestValidator lets a request type contribute cheap pre-handler validation.
// Implementations return PascalCase request field names mapped to a safe
// reason. The path lets types shared by several endpoints (reserve/amend/cancel)
// apply the right rules. Implementations run on a pointer so they may trim
// fields in place before the middleware function sees them.
type requestValidator interface {
	Validate(path string) ware.FieldErrors
}

// rejectValidation writes the 400 contract for a request that decoded cleanly
// but failed cheap field validation.
func rejectValidation(
	w http.ResponseWriter,
	request *http.Request,
	req ware.UniversalRequest,
	fields ware.FieldErrors,
) {
	rejectBadRequest(w, request, req, &badRequestError{
		reason:	"validation failed",
		fields:	fields,
	})
}

// rejectBadRequest writes the client-facing 400 contract and logs exactly one
// safe line for the rejected request.
func rejectBadRequest(
	w http.ResponseWriter,
	request *http.Request,
	req ware.UniversalRequest,
	err error,
) {
	badErr, ok := err.(*badRequestError)
	if !ok {
		badErr = newRequestDecodeError(err, "invalid request")
	}
	if badErr.fields == nil {
		badErr.fields = ware.FieldErrors{}
	}
	logRejectedRequest(request, req, badErr)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	sendJsonResponse(w, invalidRequestResponse{
		Error:		"invalid request",
		ErrorCode:	errcode.InvalidRequest,
		Fields:		badErr.fields,
	})
}

func logRejectedRequest(
	request *http.Request,
	req ware.UniversalRequest,
	err *badRequestError,
) {
	user := truncateRunes(req.User, maxEchoedRunes)
	if user == "" {
		user = "-"
	}
	log.Printf(
		"invalid request: reason=%s method=%s path=%s remote_ip=%s user=%s",
		logSafe(err.reason),
		logSafe(request.Method),
		logSafe(request.URL.Path),
		logSafe(remoteIP(request)),
		logSafe(user),
	)
}

func remoteIP(request *http.Request) string {
	if request.RemoteAddr == "" {
		return "-"
	}
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		return request.RemoteAddr
	}
	if host == "" {
		return "-"
	}
	return host
}

// logSafe keeps attacker-controlled values on one log line and strips control
// characters so one rejection always produces exactly one log entry.
func logSafe(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
}

func getCookie(request *http.Request, cookieName string) string {
	cookie, err := request.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func appendFields(obj *ware.UniversalRequest, fingerprint string, sessionKey string) {
	// When running handler unit tests, IP and Session key are empty
	// The fields should not be overwritten in this case
	if fingerprint == "" && sessionKey == "" {
		return
	}
	obj.Fingerprint = fingerprint
	obj.HashPrint = crypt.GenerateHash(fingerprint)
	obj.SessionKey = crypt.Key(sessionKey)
}

// toUniversal widens an endpoint request to the universal shape so
// server-sensed fields can be appended and the user logged uniformly.
func toUniversal [R ware.Request](obj R) ware.UniversalRequest {
	var universal ware.UniversalRequest
	utils.LoadJSON([]byte(utils.UnloadJSON(obj)), &universal)
	return universal
}

func convertTo [R ware.Request](objType *R, obj ware.UniversalRequest) {
	str := utils.UnloadJSON(obj)
	utils.LoadJSON([]byte(str), objType)
}

func close(body io.ReadCloser) {
	if err := body.Close(); err != nil {
		log.Printf("Error closing request body %v\n", err)
	}
}
