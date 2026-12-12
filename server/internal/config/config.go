package config

import (
	"log"
	"runtime"
	"slices"

	"github.com/JValtteri/qure/server/internal/clientip"
	"github.com/JValtteri/qure/server/internal/utils"
)


const CONFIG_FILE string = "config.json"

type Config struct {
	ORIGIN_URL					string
	SERVER_PORT					string
	ENABLE_TLS					bool
	CERT_FILE					string
	PRIVATE_KEY_FILE			string
	SOURCE_DIR					string
	DB_FILE_NAME				string
	MIN_USERNAME_LENGTH			int
	MIN_PASSWORD_LENGTH			int
	MAX_SESSION_AGE				utils.Epoch
	MAX_SESSIONS_PER_CLIENT		int				// Most sessions one account can have; a new session over the cap drops the oldest
	MAX_PENDIG_RESERVATION_TIME	utils.Epoch
	RESERVATION_OVERTIME		utils.Epoch		// Seeds the retention system setting on first boot
	CLEANUP_INTERVAL_MINUTES	int				// Minutes between passes that remove expired reservations and events
	TEMP_CLIENT_AGE				utils.Epoch		// undocumented
	FIRST_PASSWORD_LENGTH		int				// undocumented
	SESSION_KEY_LENGTH			int
	INSECURE_SESSION_COOKIE		bool			// Drops the Secure flag from the session cookie. Local development over plain HTTP only.
	HASH_MEMORY					uint32			// HASH settings should not be changed from defaults
	HASH_ITERATIONS				uint32			// Defaults are OWASP recommendations
	HASH_PARALLELISM			uint8
	HASH_MAX_CONCURRENT			int				// Most Argon2id operations (password hashing and comparison) running at once. 0 means the number of threads in use
	HASH_QUEUE_TIMEOUT_MS		int				// How long a request waits for a free Argon2id slot before failing as busy
	EXTRA_STRICT_SESSIONS		bool			// Enables detecting session ID counterfits. Defaults to passive blocking counterfit attempts.
	MAX_THREADS					int				// Maximum amount of Go threads allowed
	RATE_LIMIT_PER_MINUTE		float64			// Maximum allowed requests/minute per client
	RATE_LIMIT_PER_MINUTE_EVENT	float64			// Maximum allowed requests/minute per client (event info requests)
	RATE_LIMIT_BURST			float64			// Maximum allowed burst (on top of base limit)
	RATE_LIMIT_RESET_MINUTES	float32			// Interval to clear reset limiters (to purge old clients and reset counters)
	RATE_LIMIT_ALERT			uint64			// Exceeding this number of blocked requests triggers an alert in log with offending IP address and blocked request count at last limit reset
	REQUEST_SIZE_LIMIT			int64			// Maximum allowed request size in bytes. This is to protect from excessively large requests
	LOGIN_THROTTLE_MAX_FAILURES	int				// Consecutive failed logins to one account before further attempts are refused for a while
	LOGIN_THROTTLE_BASE_SECONDS	int				// First back-off window in seconds; doubles with each further failure
	LOGIN_THROTTLE_MAX_SECONDS	int				// Cap for the back-off window in seconds
	LOGIN_THROTTLE_MAX_ENTRIES	int				// Most accounts (emails) tracked by the login throttle at once
	TRUSTED_DEVICE_DAYS			int				// Lifetime in days of the trusted-device cookie set by a successful login
	TRUSTED_DEVICE_MAX_FAILURES	int				// Consecutive failed logins allowed per trusted-device cookie before its own back-off starts
	TRUSTED_PROXIES				[]string		// Reverse proxies (IP addresses, CIDR ranges) whose X-Forwarded-For / X-Real-IP headers are trusted. Empty: headers are ignored
}

// loadedConfig is set by LoadConfig at startup and is read-only afterwards.
// GetConfig returns a value copy; slice fields are cloned so callers can't
// change the loaded config through them.
var loadedConfig = Config{
	ORIGIN_URL:						"localhost",
	SERVER_PORT:					"5522",
	ENABLE_TLS:						false,
	CERT_FILE:						"cert.pem",
	PRIVATE_KEY_FILE:				"privkey.pem",
	SOURCE_DIR:						"../client/dist",
	DB_FILE_NAME:					"./db/db.gob",
	MIN_USERNAME_LENGTH:			4,
	MIN_PASSWORD_LENGTH:			8,
	MAX_SESSION_AGE:				60*60*24*30,	// max age in seconds
	MAX_SESSIONS_PER_CLIENT:		10,
	MAX_PENDIG_RESERVATION_TIME:	60*10,			// seconds
	RESERVATION_OVERTIME:			60*60,			// seconds a reservation is kept past reservation start time
	CLEANUP_INTERVAL_MINUTES:		10,
	TEMP_CLIENT_AGE: 				60*60*24*30,	// max age in seconds
	SESSION_KEY_LENGTH:				20,				// Length of the session key stored in the session cookie
	INSECURE_SESSION_COOKIE:		false,			// Session cookie is Secure unless this is set (local development only)
	FIRST_PASSWORD_LENGTH:			25,				// Automatically generated pasword length for the first admin user
	HASH_MEMORY:					19*1024,		// HASH settings should not be changed from defaults
	HASH_ITERATIONS:				2,				// Defaults are OWASP recommendations
	HASH_PARALLELISM:				1,
	HASH_MAX_CONCURRENT:			0,				// 0 is automatic: one per thread in use
	HASH_QUEUE_TIMEOUT_MS:			1000,
	EXTRA_STRICT_SESSIONS:			false,			// Active counterfit detection: High resource use
	MAX_THREADS:					0,				// 0 is automatic, set this manually if you encounter performance issues with container
	RATE_LIMIT_PER_MINUTE:			60,
	RATE_LIMIT_PER_MINUTE_EVENT:	120,			// Event data requests are more common, so a higher limit is justified
	RATE_LIMIT_BURST:				5,
	RATE_LIMIT_RESET_MINUTES:		60,
	RATE_LIMIT_ALERT:				300,
	REQUEST_SIZE_LIMIT:				30720,
	LOGIN_THROTTLE_MAX_FAILURES:	5,
	LOGIN_THROTTLE_BASE_SECONDS:	30,
	LOGIN_THROTTLE_MAX_SECONDS:		60*5,
	LOGIN_THROTTLE_MAX_ENTRIES:		10000,
	TRUSTED_DEVICE_DAYS:			90,
	TRUSTED_DEVICE_MAX_FAILURES:	3,
}

// LoadConfig reads startup settings. It must be called before the server
// starts handling requests; loaded values are frozen for the rest of the run.
// There is intentionally no runtime reload of this deployment config.
// Operational settings an administrator changes at runtime are state, not
// config: see state.GetSettings and docs/adr/0001-runtime-system-settings.md.
func LoadConfig(configName string) {
	if err := loadConfig(configName); err != nil {
		log.Fatalf("Config error: %v", err)
	}
}

// loadConfig reads and validates a config file, and configures client IP
// resolution with its TRUSTED_PROXIES (the one place they are parsed). On a
// validation error the previously loaded config and proxies are kept.
func loadConfig(configName string) error {
	raw_config := readConfig(configName)
	candidate := GetConfig()
	unmarshal(raw_config, &candidate)
	resolver, err := clientip.NewResolver(candidate.TRUSTED_PROXIES)
	if err != nil {
		return err
	}
	loadedConfig = candidate
	clientip.Use(resolver)
	log.Printf("Server url/port: %s:%s\n", loadedConfig.ORIGIN_URL, loadedConfig.SERVER_PORT)
	if loadedConfig.ENABLE_TLS {
		log.Println("TLS is Enabled")
	} else {
		log.Println("HTTP-Only mode")
	}
	if loadedConfig.SESSION_KEY_LENGTH < 20 || loadedConfig.SESSION_KEY_LENGTH > 1000 {				// Do not allow short session keys
		loadedConfig.SESSION_KEY_LENGTH = 20
	}
	if loadedConfig.MAX_SESSIONS_PER_CLIENT < 1 {			// Every account needs room for at least one session
		loadedConfig.MAX_SESSIONS_PER_CLIENT = 1
	}
	if loadedConfig.CLEANUP_INTERVAL_MINUTES < 1 {			// The cleanup ticker needs a positive interval
		loadedConfig.CLEANUP_INTERVAL_MINUTES = 1
	}
	if loadedConfig.HASH_MAX_CONCURRENT < 0 {
		loadedConfig.HASH_MAX_CONCURRENT = 0
	}
	if loadedConfig.HASH_QUEUE_TIMEOUT_MS < 0 {
		loadedConfig.HASH_QUEUE_TIMEOUT_MS = 0
	}
	var osThreads = runtime.GOMAXPROCS(loadedConfig.MAX_THREADS)
	log.Printf("Detected %v available OS Threads\n", osThreads)
	osThreads = runtime.GOMAXPROCS(loadedConfig.MAX_THREADS)
	log.Printf("Using %v threads\n", osThreads)
	if len(loadedConfig.TRUSTED_PROXIES) > 0 {
		log.Printf("Trusted proxies: %v\n", loadedConfig.TRUSTED_PROXIES)
	}
	return nil
}

// GetConfig returns a copy of the frozen startup configuration.
func GetConfig() Config {
	cfg := loadedConfig
	cfg.TRUSTED_PROXIES = slices.Clone(loadedConfig.TRUSTED_PROXIES)
	return cfg
}

func readConfig(fileName string) []byte {
	raw_config := utils.ReadFile(fileName)
	return raw_config
}

func unmarshal(data []byte, config any) {
	err := utils.LoadJSON(data, config)
	if err != nil {
		log.Fatalf("JSON unmarshal error: %v" , err)
	}
}
