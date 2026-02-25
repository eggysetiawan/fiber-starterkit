package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jameskeane/bcrypt"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

type Config struct {
	*viper.Viper

	errorHandler fiber.ErrorHandler
	fiber        *fiber.Config
	ViperMutex   sync.RWMutex
}

var AppConfig *Config

var defaultErrorHandler = func(c *fiber.Ctx, err error) error {
	// Status code defaults to 500
	code := fiber.StatusInternalServerError

	// Set error message
	// message := err.Error()

	// Check if it's a fiber.Error type
	// if e, ok := err.(*fiber.Error); ok {
	// 	code = e.Code
	// 	message = e.Message
	// }

	// TODO: Check return type for the client, JSON, HTML, YAML or any other (API vs web)

	// Return HTTP response
	c.Set(fiber.HeaderContentType, fiber.MIMETextPlainCharsetUTF8)
	c.Status(code)

	// Render default error view
	return err
}

func New() *Config {
	config := &Config{
		Viper: viper.New(),
	}

	// Set default configurations
	config.setDefaults()

	// Select the .env file
	config.SetConfigName(".env")
	config.SetConfigType("env")
	config.AddConfigPath(".")

	// Automatically refresh environment variables
	config.AutomaticEnv()

	// Read configuration
	if err := config.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Println("failed to read configuration:", err.Error())
			os.Exit(1)
		}
	}

	config.SetErrorHandler(defaultErrorHandler)

	// Set Fiber configurations
	config.setFiberConfig()

	AppConfig = config

	return config
}
func (c *Config) SafeGetString(key string) string {
	c.ViperMutex.RLock()
	defer c.ViperMutex.RUnlock()
	return c.SafeGetString(key)
}

func (c *Config) SafeGetInt(key string) int {
	c.ViperMutex.RLock()
	defer c.ViperMutex.RUnlock()
	return c.GetInt(key)
}
func (c *Config) SafeGetInt64(key string) int64 {
	c.ViperMutex.RLock()
	defer c.ViperMutex.RUnlock()
	return c.GetInt64(key)
}

func (c *Config) SafeGetTime(key string) time.Time {
	c.ViperMutex.RLock()
	defer c.ViperMutex.RUnlock()
	return c.GetTime(key)
}

func (c *Config) SafeGetDuration(key string) time.Duration {
	c.ViperMutex.RLock()
	defer c.ViperMutex.RUnlock()
	return c.GetDuration(key)
}

func (c *Config) SafeGetBool(key string) bool {
	c.ViperMutex.RLock()
	defer c.ViperMutex.RUnlock()
	return c.GetBool(key)
}

func (c *Config) SafeSet(key string, value interface{}) {
	c.ViperMutex.Lock()
	defer c.ViperMutex.Unlock()
	c.Set(key, value)
}

func (config *Config) SetErrorHandler(errorHandler fiber.ErrorHandler) {
	config.errorHandler = errorHandler
}

func (config *Config) ConnectDBSlave() (db *sqlx.DB, err error) {
	dbDriver := config.SafeGetString("DB_SLAVE_CONNECTION")
	dbHost := config.SafeGetString("DB_SLAVE_HOST")
	dbUser := config.SafeGetString("DB_SLAVE_USERNAME")
	dbPass := config.SafeGetString("DB_SLAVE_PASSWORD")
	dbPort := config.SafeGetString("DB_SLAVE_PORT")
	dbName := config.SafeGetString("DB_SLAVE_DATABASE")

	dbTimeout := config.SafeGetString("DB_SLAVE_TIMEOUT")
	dbMaxConn := config.GetInt("DB_SLAVE_MAX_CONN")

	dbMaxIdleConn := config.GetInt("DB_SLAVE_MAX_IDLE_CONN")

	dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&loc=Asia%2FJakarta&timeout=" + dbTimeout + "s"
	fmt.Println("slave relia dsn: ", dsn)
	// dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&timeout=" + dbTimeout + "s"

	db, err = sqlx.Open(dbDriver, dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(dbMaxConn)
	db.SetMaxIdleConns(dbMaxIdleConn)
	db.SetConnMaxLifetime(3 * time.Minute)

	return db, nil
}
func (config *Config) ConnectDB() (db *sqlx.DB, err error) {

	dbDriver := config.SafeGetString("DB_CONNECTION")
	dbHost := config.SafeGetString("DB_HOST")
	dbUser := config.SafeGetString("DB_USERNAME")
	dbPass := config.SafeGetString("DB_PASSWORD")
	dbPort := config.SafeGetString("DB_PORT")
	dbName := config.SafeGetString("DB_DATABASE")

	dbTimeout := config.SafeGetString("DB_TIMEOUT")
	dbMaxConn := config.GetInt("DB_MAX_CONN")

	dbMaxIdleConn := config.GetInt("DB_MAX_IDLE_CONN")

	dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&loc=Asia%2FJakarta&timeout=" + dbTimeout + "s"
	fmt.Println("master relia dsn: ", dsn)

	db, err = sqlx.Open(dbDriver, dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(dbMaxConn)
	db.SetMaxIdleConns(dbMaxIdleConn)
	db.SetConnMaxLifetime(3 * time.Minute)

	return db, nil
}

func (config *Config) ConnectDBSlaveActivity() (db *sqlx.DB, err error) {
	dbDriver := config.SafeGetString("DB_SLAVE_ACTIVITY_CONNECTION")
	dbHost := config.SafeGetString("DB_SLAVE_ACTIVITY_HOST")
	dbUser := config.SafeGetString("DB_SLAVE_ACTIVITY_USERNAME")
	dbPass := config.SafeGetString("DB_SLAVE_ACTIVITY_PASSWORD")
	dbPort := config.SafeGetString("DB_SLAVE_ACTIVITY_PORT")
	dbName := config.SafeGetString("DB_SLAVE_ACTIVITY_DATABASE")

	dbTimeout := config.SafeGetString("DB_SLAVE_ACTIVITY_TIMEOUT")
	dbMaxConn := config.GetInt("DB_SLAVE_ACTIVITY_MAX_CONN")

	dbMaxIdleConn := config.GetInt("DB_SLAVE_ACTIVITY_MAX_IDLE_CONN")

	dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&loc=Asia%2FJakarta&timeout=" + dbTimeout + "s"
	fmt.Println("slave activity dsn: ", dsn)
	// dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&timeout=" + dbTimeout + "s"

	db, err = sqlx.Open(dbDriver, dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(dbMaxConn)
	db.SetMaxIdleConns(dbMaxIdleConn)
	db.SetConnMaxLifetime(3 * time.Minute)

	return db, nil
}
func (config *Config) ConnectDBActivity() (db *sqlx.DB, err error) {

	dbDriver := config.SafeGetString("DB_ACTIVITY_CONNECTION")
	dbHost := config.SafeGetString("DB_ACTIVITY_HOST")
	dbUser := config.SafeGetString("DB_ACTIVITY_USERNAME")
	dbPass := config.SafeGetString("DB_ACTIVITY_PASSWORD")
	dbPort := config.SafeGetString("DB_ACTIVITY_PORT")
	dbName := config.SafeGetString("DB_ACTIVITY_DATABASE")

	dbTimeout := config.SafeGetString("DB_ACTIVITY_TIMEOUT")
	dbMaxConn := config.GetInt("DB_ACTIVITY_MAX_CONN")

	dbMaxIdleConn := config.GetInt("DB_ACTIVITY_MAX_IDLE_CONN")

	dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&loc=Asia%2FJakarta&timeout=" + dbTimeout + "s"
	fmt.Println("master activity dsn: ", dsn)

	db, err = sqlx.Open(dbDriver, dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(dbMaxConn)
	db.SetMaxIdleConns(dbMaxIdleConn)
	db.SetConnMaxLifetime(3 * time.Minute)

	return db, nil
}

func (config *Config) ConnectDBMMS() (db *sqlx.DB, err error) {

	dbDriver := config.SafeGetString("DB_MMS_CONNECTION")
	dbHost := config.SafeGetString("DB_MMS_HOST")
	dbUser := config.SafeGetString("DB_MMS_USERNAME")
	dbPass := config.SafeGetString("DB_MMS_PASSWORD")
	dbPort := config.SafeGetString("DB_MMS_PORT")
	dbName := config.SafeGetString("DB_MMS_DATABASE")

	dbTimeout := string(config.SafeGetString("DB_TIMEOUT"))
	dbMaxConn, err := strconv.Atoi(config.SafeGetString("DB_MAX_CONN"))
	if err != nil {
		return nil, err
	}

	dbMaxIdleConn, err := strconv.Atoi(config.SafeGetString("DB_MAX_IDLE_CONN"))
	if err != nil {
		return nil, err
	}
	dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&timeout=" + dbTimeout + "s"

	db, err = sqlx.Open(dbDriver, dsn)
	if err != nil {
		return nil, err
	}

	// _, err = db.Exec("SET sql_mode=(SELECT REPLACE(@@sql_mode,'ONLY_FULL_GROUP_BY',''));")

	db.SetMaxOpenConns(dbMaxConn)
	db.SetMaxIdleConns(dbMaxIdleConn)
	db.SetConnMaxLifetime(3 * time.Minute)

	return db, nil
}

func (config *Config) setDefaults() {
	// Set default App configuration
	config.SetDefault("RITEL_TYPE", "'FMS RITEL','RITEL'")
	config.SetDefault("CHAIN_TYPE", "'FMS CHAIN','CHAIN'")
	config.SetDefault("PARTNERSHIP_TYPE", "'PARTNERSHIP','PARTNERSHIP BRIZZI KERJASAMA','PARTNERSHIP ECOMMERCE','PARTNERSHIP MERAH PUTIH','PARTNERSHIP NON-PROFIT','PARTNERSHIP PROFIT'")
	config.SetDefault("APP_NAME", "fiber")
	config.SetDefault("APP_URL", config.SafeGetString("APP_URL"))
	config.SetDefault("SERVER_PORT", config.SafeGetString("SERVER_PORT"))
	config.SetDefault("APP_ENV", config.SafeGetString("APP_ENV"))
	config.SetDefault("ACCEPTED_SWITCH", "PSW X,PSW EDC,QRIS")

	// Set default database configuration
	config.SetDefault("DB_CONNECTION", config.SafeGetString("DB_CONNECTION"))
	config.SetDefault("DB_HOST", config.SafeGetString("DB_HOST"))
	config.SetDefault("DB_USERNAME", config.SafeGetString("DB_USERNAME"))
	config.SetDefault("DB_PASSWORD", config.SafeGetString("DB_PASSWORD"))
	config.SetDefault("DB_PORT", config.SafeGetString("DB_PORT"))
	config.SetDefault("DB_DATABASE", config.SafeGetString("DB_DATABASE"))
	config.SetDefault("DB_MAX_CONN", config.SafeGetString("DB_MAX_CONN"))
	config.SetDefault("DB_TIMEOUT", "1000")
	config.SetDefault("DB_MAX_IDLE_CONN", config.SafeGetString("DB_MAX_IDLE_CONN"))
	config.SetDefault("NFS_DAYS", config.SafeGetString("NFS_DAYS"))
	config.SetDefault("EJOL_DIRECTORY_LOG", config.SafeGetString("EJOL_DIRECTORY_LOG"))
	config.SetDefault("SERVICE_LOG", config.SafeGetString("SERVICE_LOG"))
	config.SetDefault("EJLOG_DIRECTORY", config.SafeGetString("EJLOG_DIRECTORY"))
	config.SetDefault("RELIABILITY_CACHE_TIMEOUT_IN_SECOND", 420)
	config.SetDefault("RELIABILITY_QUERY_VERSION", 2)
	config.SetDefault("REMOVE_RELIABILITY_DAY", 10)
	config.SetDefault("REMOVE_PTL_DAY", 30)
	config.SetDefault("REMOVE_LOGON_DAY", 30)
	config.SetDefault("REMOVE_HEARTBEAT_MINUTE", 60)
	config.SetDefault("APP_ENV", "production")
	config.SetDefault("RELIABILITY_JOB_DELAY_MINUTE", 0)
	config.SetDefault("REMOVE_HISTORICAL_REGION_DAY", 300)
	config.SetDefault("REMOVE_HISTORICAL_MAINBRANCH_DAY", 300)
	config.SetDefault("BRIGATE_LIST_TRX_MAX_PAGE", 20)
	config.SetDefault("UPDATE_EVENT_WORKER", 5)

	// config.SetDefault("APP_VERSION", "v1.2.122")
	config.SetDefault("APP_VERSION", "v1.2")
	config.SetDefault("RELIABILITY_INSERT_WORKER", 5)
	config.SetDefault("RELIABILITY_UPDATE_WORKER", 10000)
	config.SetDefault("RELIABILITY_DELETE_WORKER", 10)
	config.SetDefault("RELIABILITY_CONSOLE_WORKER", 1000)
	config.SetDefault("ACTIVITY_CONSOLE_WORKER", 28)
	config.SetDefault("RELIABILITY_JOB_SLEEP", 0)
	config.SetDefault("RELIABILITY_JOB_EVERY", 10)

	config.SetDefault("ACTIVITY_JOB_DELAY_MINUTE", 0)
	config.SetDefault("ACTIVITY_JOB_SLEEP", 0)
	config.SetDefault("ACTIVITY_JOB_EVERY", 30)
	config.SetDefault("ACTIVITY_CACHE_TIMEOUT_IN_SECOND", 900)

	config.SetDefault("ACTIVITY_JOB_EVERY", 30)
	config.SetDefault("REMOVE_VENDOR_VISIT_DAY", 60)
	config.SetDefault("REMOVE_UKER_VISIT_DAY", 60)
	config.SetDefault("INSTALL_DATE_TRESHOLD", -90)
	config.SetDefault("BRIGATE_BASE_URL", "http://api.close.dev.bri.co.id:5557")
	config.SetDefault("BRIGATE_LIST_TRX_USER", "portalEchannel")
	config.SetDefault("BRIGATE_LIST_TRX_PASS", "P@ssw0rdPortal3Channel")
	config.SetDefault("BRIGATE_LIST_TRX_LIMIT_PAGE", 1000)
	config.SetDefault("X_DATAHUB_USER", "90144661")
	config.SetDefault("X_DATAHUB_CHANNEL", "MMAP")
	config.SetDefault("LAST_MONTH_ACTIVITY", 1)
	config.SetDefault("ACTIVITY_CONSOLE_WORKER", 28)
	config.SetDefault("ACTIVITY_CACHE_TIMEOUT_IN_SECOND", 7200)
	config.SetDefault("REMOVE_ACTIVITY_DAY", 60)
	config.SetDefault("LAST_MONTH_ACTIVITY_DAY", 30)
	config.SetDefault("APP_MODE", "api")
	config.SetDefault("MIN_AMOUNT_ACTIVITIES", "10000")
	config.SetDefault("USE_CACHE_LIST_TID", true)
	config.SetDefault("CACHE_COMPRESS", false)

	// new
	config.SetDefault("LIST_TID_PAGE_RANGE_HOUR", 3)
	config.SetDefault("REDIS_WRITE_TO", 300)
	config.SetDefault("REDIS_READ_TO", 300)
	config.SetDefault("REDIS_DIAL_TO", 300)
	config.SetDefault("REDIS_BATCH_SPOPN_COUNT", 1000)
	config.SetDefault("LIMIT_TID_PERPAGE", 500)

	// Set default hasher configuration
	config.SetDefault("HASHER_DRIVER", "argon2id")
	config.SetDefault("HASHER_MEMORY", 131072)
	config.SetDefault("HASHER_ITERATIONS", 4)
	config.SetDefault("HASHER_PARALLELISM", 4)
	config.SetDefault("HASHER_SALTLENGTH", 16)
	config.SetDefault("HASHER_KEYLENGTH", 32)
	config.SetDefault("HASHER_ROUNDS", bcrypt.DefaultRounds)

	// Set default session configuration
	// config.SetDefault("SESSION_PROVIDER", "mysql")
	// config.SetDefault("SESSION_KEYPREFIX", "session")
	// config.SetDefault("SESSION_HOST", "localhost")
	// config.SetDefault("SESSION_PORT", 3306)
	// config.SetDefault("SESSION_USERNAME", "fiber")
	// config.SetDefault("SESSION_PASSWORD", "secret")
	// config.SetDefault("SESSION_DATABASE", "boilerplate")
	// config.SetDefault("SESSION_TABLENAME", "sessions")
	// config.SetDefault("SESSION_LOOKUP", "cookie:session_id")
	// config.SetDefault("SESSION_DOMAIN", "")
	// config.SetDefault("SESSION_SAMESITE", "Lax")
	// config.SetDefault("SESSION_EXPIRATION", "12h")
	// config.SetDefault("SESSION_SECURE", false)
	// config.SetDefault("SESSION_GCINTERVAL", "1m")

	// Set default Fiber configuration
	config.SetDefault("FIBER_PREFORK", false)
	config.SetDefault("FIBER_SERVERHEADER", "")
	config.SetDefault("FIBER_STRICTROUTING", false)
	config.SetDefault("FIBER_CASESENSITIVE", false)
	config.SetDefault("FIBER_IMMUTABLE", false)
	config.SetDefault("FIBER_UNESCAPEPATH", false)
	config.SetDefault("FIBER_ETAG", false)
	config.SetDefault("FIBER_BODYLIMIT", 4194304)
	config.SetDefault("FIBER_CONCURRENCY", 262144)
	config.SetDefault("FIBER_VIEWS", "html")
	config.SetDefault("FIBER_VIEWS_DIRECTORY", "resources/views")
	config.SetDefault("FIBER_VIEWS_RELOAD", false)
	config.SetDefault("FIBER_VIEWS_DEBUG", false)
	config.SetDefault("FIBER_VIEWS_LAYOUT", "embed")
	config.SetDefault("FIBER_VIEWS_DELIMS_L", "{{")
	config.SetDefault("FIBER_VIEWS_DELIMS_R", "}}")
	config.SetDefault("FIBER_READTIMEOUT", 0)
	config.SetDefault("FIBER_WRITETIMEOUT", 0)
	config.SetDefault("FIBER_IDLETIMEOUT", 0)
	config.SetDefault("FIBER_READBUFFERSIZE", 4096)
	config.SetDefault("FIBER_WRITEBUFFERSIZE", 4096)
	config.SetDefault("FIBER_COMPRESSEDFILESUFFIX", ".fiber.gz")
	config.SetDefault("FIBER_PROXYHEADER", "")
	config.SetDefault("FIBER_GETONLY", false)
	config.SetDefault("FIBER_DISABLEKEEPALIVE", false)
	config.SetDefault("FIBER_DISABLEDEFAULTDATE", false)
	config.SetDefault("FIBER_DISABLEDEFAULTCONTENTTYPE", false)
	config.SetDefault("FIBER_DISABLEHEADERNORMALIZING", false)
	config.SetDefault("FIBER_DISABLESTARTUPMESSAGE", false)
	config.SetDefault("FIBER_REDUCEMEMORYUSAGE", false)

	// Set default Custom Access Logger middleware configuration
	// config.SetDefault("MW_ACCESS_LOGGER_ENABLED", true)
	// config.SetDefault("MW_ACCESS_LOGGER_TYPE", "console")
	// config.SetDefault("MW_ACCESS_LOGGER_FILENAME", "access.log")
	// config.SetDefault("MW_ACCESS_LOGGER_MAXSIZE", 500)
	// config.SetDefault("MW_ACCESS_LOGGER_MAXAGE", 28)
	// config.SetDefault("MW_ACCESS_LOGGER_MAXBACKUPS", 3)
	// config.SetDefault("MW_ACCESS_LOGGER_LOCALTIME", false)
	// config.SetDefault("MW_ACCESS_LOGGER_COMPRESS", false)

	// Set default Force HTTPS middleware configuration
	config.SetDefault("MW_FORCE_HTTPS_ENABLED", false)

	// Set default Force trailing slash middleware configuration
	config.SetDefault("MW_FORCE_TRAILING_SLASH_ENABLED", false)

	// Set default HSTS middleware configuration
	config.SetDefault("MW_HSTS_ENABLED", false)
	config.SetDefault("MW_HSTS_MAXAGE", 31536000)
	config.SetDefault("MW_HSTS_INCLUDESUBDOMAINS", true)
	config.SetDefault("MW_HSTS_PRELOAD", false)

	// Set default Suppress WWW middleware configuration
	config.SetDefault("MW_SUPPRESS_WWW_ENABLED", true)

	// Set default Fiber Cache middleware configuration
	config.SetDefault("MW_FIBER_CACHE_ENABLED", false)
	config.SetDefault("MW_FIBER_CACHE_EXPIRATION", "1m")
	config.SetDefault("MW_FIBER_CACHE_CACHECONTROL", false)

	// Set default Fiber Compress middleware configuration
	config.SetDefault("MW_FIBER_COMPRESS_ENABLED", false)
	config.SetDefault("MW_FIBER_COMPRESS_LEVEL", 0)

	// Set default Fiber CORS middleware configuration
	config.SetDefault("MW_FIBER_CORS_ENABLED", true)
	config.SetDefault("MW_FIBER_CORS_ALLOWORIGINS", "*")
	config.SetDefault("MW_FIBER_CORS_ALLOWMETHODS", "*")
	config.SetDefault("MW_FIBER_CORS_ALLOWHEADERS", "*")
	config.SetDefault("MW_FIBER_CORS_ALLOWCREDENTIALS", true)
	config.SetDefault("MW_FIBER_CORS_EXPOSEHEADERS", "Authorization")
	config.SetDefault("MW_FIBER_CORS_MAXAGE", 0)

	// Set default Fiber CSRF middleware configuration
	config.SetDefault("MW_FIBER_CSRF_ENABLED", false)
	config.SetDefault("MW_FIBER_CSRF_TOKENLOOKUP", "header:X-CSRF-Token")
	config.SetDefault("MW_FIBER_CSRF_COOKIE_NAME", "_csrf")
	config.SetDefault("MW_FIBER_CSRF_COOKIE_SAMESITE", "Strict")
	config.SetDefault("MW_FIBER_CSRF_COOKIE_EXPIRES", "24h")
	config.SetDefault("MW_FIBER_CSRF_CONTEXTKEY", "csrf")

	// Set default Fiber ETag middleware configuration
	config.SetDefault("MW_FIBER_ETAG_ENABLED", false)
	config.SetDefault("MW_FIBER_ETAG_WEAK", false)

	// Set default Fiber Expvar middleware configuration
	config.SetDefault("MW_FIBER_EXPVAR_ENABLED", false)

	// Set default Fiber Favicon middleware configuration
	config.SetDefault("MW_FIBER_FAVICON_ENABLED", false)
	config.SetDefault("MW_FIBER_FAVICON_FILE", "")
	config.SetDefault("MW_FIBER_FAVICON_CACHECONTROL", "public, max-age=31536000")

	// Set default Fiber Limiter middleware configuration
	config.SetDefault("MW_FIBER_LIMITER_ENABLED", false)
	config.SetDefault("MW_FIBER_LIMITER_MAX", 5)
	config.SetDefault("MW_FIBER_LIMITER_DURATION", "1m")

	// Set default Fiber Monitor middleware configuration
	config.SetDefault("MW_FIBER_MONITOR_ENABLED", false)

	// Set default Fiber Pprof middleware configuration
	config.SetDefault("MW_FIBER_PPROF_ENABLED", false)

	// Set default Fiber Recover middleware configuration
	config.SetDefault("MW_FIBER_RECOVER_ENABLED", true)

	// Set default Fiber RequestID middleware configuration
	config.SetDefault("MW_FIBER_REQUESTID_ENABLED", false)
	config.SetDefault("MW_FIBER_REQUESTID_HEADER", "X-Request-ID")
	config.SetDefault("MW_FIBER_REQUESTID_CONTEXTKEY", "requestid")
	config.SetDefault("PLAIN_PREFIX", 9)
	config.SetDefault("PLAIN_SUFFIX", 4)

	config.SetDefault("SLA_ONBOARDING_PERIOD", config.GetInt("SLA_ONBOARDING_PERIOD"))

	config.SetDefault("WORKER_HK", 10)
	config.SetDefault("LIMIT_QUERY_HK", 10000)
	config.SetDefault("SLA_ONBOARDING_CONSOLE_WORKER", config.GetInt("SLA_ONBOARDING_CONSOLE_WORKER"))
}

func (config *Config) setFiberConfig() {
	config.fiber = &fiber.Config{
		AppName: config.SafeGetString("APP_NAME"),
		// ColorScheme:               fiber.DefaultColors,
		Prefork:                   config.GetBool("FIBER_PREFORK"),
		ServerHeader:              config.SafeGetString("FIBER_SERVERHEADER"),
		StrictRouting:             config.GetBool("FIBER_STRICTROUTING"),
		CaseSensitive:             config.GetBool("FIBER_CASESENSITIVE"),
		Immutable:                 config.GetBool("FIBER_IMMUTABLE"),
		UnescapePath:              config.GetBool("FIBER_UNESCAPEPATH"),
		ETag:                      config.GetBool("FIBER_ETAG"),
		BodyLimit:                 config.GetInt("FIBER_BODYLIMIT"),
		Concurrency:               config.GetInt("FIBER_CONCURRENCY"),
		ReadTimeout:               config.GetDuration("FIBER_READTIMEOUT"),
		WriteTimeout:              config.GetDuration("FIBER_WRITETIMEOUT"),
		IdleTimeout:               config.GetDuration("FIBER_IDLETIMEOUT"),
		ReadBufferSize:            config.GetInt("FIBER_READBUFFERSIZE"),
		WriteBufferSize:           config.GetInt("FIBER_WRITEBUFFERSIZE"),
		CompressedFileSuffix:      config.SafeGetString("FIBER_COMPRESSEDFILESUFFIX"),
		ProxyHeader:               config.SafeGetString("FIBER_PROXYHEADER"),
		GETOnly:                   config.GetBool("FIBER_GETONLY"),
		ErrorHandler:              config.errorHandler,
		DisableKeepalive:          config.GetBool("FIBER_DISABLEKEEPALIVE"),
		DisableDefaultDate:        config.GetBool("FIBER_DISABLEDEFAULTDATE"),
		DisableDefaultContentType: config.GetBool("FIBER_DISABLEDEFAULTCONTENTTYPE"),
		DisableHeaderNormalizing:  config.GetBool("FIBER_DISABLEHEADERNORMALIZING"),
		DisableStartupMessage:     config.GetBool("FIBER_DISABLESTARTUPMESSAGE"),
		ReduceMemoryUsage:         config.GetBool("FIBER_REDUCEMEMORYUSAGE"),
		EnablePrintRoutes:         config.GetBool("FIBER_PRINTROUTES"),
		//

		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
	}
}

func (config *Config) GetFiberConfig() *fiber.Config {
	return config.fiber
}

func (config *Config) ConnectRedis(db int) (*redis.Client, error) {
	addr := fmt.Sprintf("%s:%s", config.SafeGetString("REDIS_HOST"), config.SafeGetString("REDIS_PORT"))

	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     config.SafeGetString("REDIS_PASSWORD"),             // no password set
		DB:           db,                                                 // use default DB
		DialTimeout:  config.GetDuration("REDIS_DIAL_TO") * time.Second,  // Time to wait for connection
		ReadTimeout:  config.GetDuration("REDIS_READ_TO") * time.Second,  // Time to wait for reading data
		WriteTimeout: config.GetDuration("REDIS_WRITE_TO") * time.Second, // Time to wait for writing data
	})
	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		return nil, err
	}

	return rdb, nil
}

func (cfg *Config) IsLocalEnv() bool {
	return cfg.SafeGetString("APP_ENV") == "local"
}

func (cfg *Config) IsProductionEnv() bool {
	return cfg.SafeGetString("APP_ENV") == "production"
}
