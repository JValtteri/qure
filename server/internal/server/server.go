package server

import (
	"fmt"
	"log"
	"time"
	"syscall"
	"context"
	"net/http"
	"os/signal"

	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	c "github.com/JValtteri/qure/server/internal/config"
	R "github.com/JValtteri/qure/server/internal/server/ratelimiter"
)


func Server() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer stop()

	loadConfigAndInitHash(c.CONFIG_FILE)
	state.Initialize()
	setupFirstAdminUser("admin", crypt.CreateHumanReadableKey)

	mux := http.NewServeMux()	// Init server mux
	setupHandlers(mux)
	go start(newServer(mux, c.GetConfig().SERVER_PORT))
	janitor := startJanitor(ctx, cleanupInterval(), func() { cleanupPass(utils.EpochNow()) })

	<-ctx.Done()				// Wait for Ctrl+C or other stop signal
	<-janitor					// A cleanup pass still running finishes before the final save
	state.Save(c.GetConfig().DB_FILE_NAME)
	state.WaitForSave()			// A save already running must finish before exit
}

// loadConfigAndInitHash is the single startup path for settings. Hash
// parameters are built from the loaded config before any passwords are hashed.
func loadConfigAndInitHash(configName string) {
	c.LoadConfig(configName)		// Also configures the trusted proxies
	crypt.InitHashParameters()
	ware.InitLoginThrottle()
}

func setupHandlers(mux *http.ServeMux) {
	// Set IP based rate limit
	baseRule := R.NewIPLimiterRule(R.RateLimiterConfig{
		MaxTokens:			c.GetConfig().RATE_LIMIT_BURST,
		TokensPerMinute:	c.GetConfig().RATE_LIMIT_PER_MINUTE / 2,
		ResetMinutes:		c.GetConfig().RATE_LIMIT_RESET_MINUTES,
		AlertLimit:			c.GetConfig().RATE_LIMIT_ALERT,
	})
	fastRule := R.NewIPLimiterRule(R.RateLimiterConfig{
		MaxTokens:			c.GetConfig().RATE_LIMIT_BURST,
		TokensPerMinute:	c.GetConfig().RATE_LIMIT_PER_MINUTE,
		ResetMinutes:		c.GetConfig().RATE_LIMIT_RESET_MINUTES,
		AlertLimit:			c.GetConfig().RATE_LIMIT_ALERT,
	})
	fileHandler(mux, "/css/",		"/css")
	fileHandler(mux, "/js/",		"/js")
	fileHandler(mux, "/img/",		"/img")
	fileHandler(mux, "/assets/",	"/assets")
	fileHandler(mux, "/",			"")
	handlerFunc(mux, "POST /api/events",				getEvents,				fastRule)
	handlerFunc(mux, "POST /api/event",					getEvent,				fastRule)
	handlerFunc(mux, "POST /api/session/auth",			authenticateSession,	baseRule)
	handlerFunc(mux, "POST /api/user/login",			loginUser,				baseRule)
	handlerFunc(mux, "POST /api/user/logout",			logoutUser,				baseRule)
	handlerFunc(mux, "POST /api/user/list",				userReservations,		baseRule)
	handlerFunc(mux, "POST /api/user/reserve",			makeReservation,		baseRule)
	handlerFunc(mux, "POST /api/user/amend",			editReservation,		baseRule)
	handlerFunc(mux, "POST /api/user/cancel",			cancelReservation,		baseRule)
	handlerFunc(mux, "POST /api/user/register",			registerUser,			baseRule)
	handlerFunc(mux, "POST /api/user/change",			changePassword,			baseRule)
	handlerFunc(mux, "POST /api/user/convert",			convertAccount,			baseRule)
	handlerFunc(mux, "POST /api/user/delete",			deleteUser,				baseRule)
	handlerFunc(mux, "POST /api/staff/signup",			staffSignup,			baseRule)
	handlerFunc(mux, "POST /api/staff/cancel",			staffCancel,			baseRule)
	handlerFunc(mux, "POST /api/admin/create",			createEvent,			baseRule)
	handlerFunc(mux, "PUT  /api/admin/edit",			editEvent,				baseRule)
	handlerFunc(mux, "POST /api/admin/remove",			deleteEvent,			baseRule)
	handlerFunc(mux, "POST /api/admin/reservations",	getEventReservations,	baseRule)
	handlerFunc(mux, "POST /api/admin/users",			getAllUsers,			baseRule)
	handlerFunc(mux, "POST /api/admin/user/delete",		adminDeleteUser,		baseRule)
	handlerFunc(mux, "POST /api/admin/user/role",		adminChangeUserRole,	baseRule)
	handlerFunc(mux, "POST /api/admin/user/password",	adminChangeUserPassword,	baseRule)
	handlerFunc(mux, "POST /api/admin/user/list",		adminUserReservations,	baseRule)
	handlerFunc(mux, "POST /api/admin/reservation/amend",	adminAmendReservation,	baseRule)
	handlerFunc(mux, "POST /api/admin/reservation/cancel",	adminCancelReservation,	baseRule)
	handlerFunc(mux, "POST /api/admin/reservation/email",	adminRevealReservationEmail,	baseRule)
	handlerFunc(mux, "POST /api/admin/settings",		getSystemSettings,		baseRule)
	handlerFunc(mux, "PUT /api/admin/settings",			updateSystemSettings,	baseRule)
	handlerFunc(mux, "POST /api/settings",				getPublicSettings,		fastRule)
}

func handlerFunc(
	mux *http.ServeMux,
	pattern string,
	handler func(w http.ResponseWriter, request *http.Request),
	limitRule *R.IPLimiter,
) {
	mux.HandleFunc(
		pattern,
		R.RateLimiter(limitRule,
			handler,
		),
	)
}

func fileHandler(mux *http.ServeMux, route string, filePath string) {
	fileDir := fmt.Sprintf("%s%s", c.GetConfig().SOURCE_DIR, filePath)
	fileServer := http.FileServer(http.Dir(fileDir))
	mux.Handle(route, http.StripPrefix(route, fileServer))			// Strip the route prefix and attach the file server
}

func start(srv *http.Server) {
	log.Println("Server UP")
	if c.GetConfig().ENABLE_TLS {
		err := startTLS(srv)
		log.Fatal(err)
	} else {
		err := startNonTLS(srv)
		log.Fatal(err)
	}
}

func startTLS(srv *http.Server) error {
	err := srv.ListenAndServeTLS(
		c.GetConfig().CERT_FILE,
		c.GetConfig().PRIVATE_KEY_FILE,
	)
	return err
}

func startNonTLS(srv *http.Server) error {
	err := srv.ListenAndServe()
	return err
}

func newServer(mux *http.ServeMux, port string) *http.Server {
	srv := &http.Server{
		Addr:			fmt.Sprintf(":%v", port),
		Handler:		mux,
		ReadTimeout:	1 * time.Second,
		WriteTimeout:	3 * time.Second,
		IdleTimeout:	5 * time.Second,
		ErrorLog: 		nil,				// nil = uses standard log package
	}
	return srv
}
