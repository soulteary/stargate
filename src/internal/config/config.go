package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	logger "github.com/soulteary/logger-kit/v3"

	"github.com/soulteary/stargate/src/internal/i18n"
)

// log is the package-level logger instance
var log *logger.Logger

// SessionExpiration is the session expiration time
const SessionExpiration = 24 * time.Hour

// Rate-limit defaults. They are the fallback used by handlers that run without
// Initialize (unit tests) and the source of the documented DefaultValue below,
// so the two can never drift apart.
const (
	DefaultRateLimitLoginMax        = 10
	DefaultRateLimitVerificationMax = 5
	DefaultRateLimitWindow          = time.Minute
)

// DefaultLoginUniformResendCooldown is the documented default of
// LOGIN_UNIFORM_RESEND_COOLDOWN and the fallback used by handlers that run
// without Initialize. It equals Herald's default RESEND_COOLDOWN.
const DefaultLoginUniformResendCooldown = 60 * time.Second

var (
	Debug = EnvVariable{
		Name:           "DEBUG",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	AuthHost = EnvVariable{
		Name:           "AUTH_HOST",
		Required:       true,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateNotEmptyString,
	}

	ThemeDir      = EnvVariable{Name: "THEME_DIR", Validator: ValidateAny}
	ThemeSafeMode = EnvVariable{Name: "THEME_SAFE_MODE", DefaultValue: "false", PossibleValues: []string{"true", "false"}, Validator: ValidateCaseInsensitivePossibleValues}

	LoginSupportURL = EnvVariable{Name: "LOGIN_SUPPORT_URL", PossibleValues: []string{"HTTPS URL or mailto address"}, Validator: ValidateLoginSupportURL}

	LoginPageTitle = EnvVariable{
		Name:           "LOGIN_PAGE_TITLE",
		Required:       false,
		DefaultValue:   "Stargate - Login",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	LoginPageFooterText = EnvVariable{
		Name:           "LOGIN_PAGE_FOOTER_TEXT",
		Required:       false,
		DefaultValue:   "Copyright © 2024 - Stargate",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	Passwords = EnvVariable{
		Name:           "PASSWORDS",
		Required:       false, // Required only when WardenEnabled=false; see Initialize()
		DefaultValue:   "",
		PossibleValues: []string{"algorithm:pass1|pass2|pass3"},
		Validator:      ValidatePasswordsOrEmpty,
		Sensitive:      true,
	}

	PasswordHeaderAuthEnabled = EnvVariable{
		Name:           "PASSWORD_HEADER_AUTH_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	// Opt-in: a Stargate-Password request is compared only when a proxy in
	// TRUSTED_PROXIES delivered it together with the client address. Without
	// it such a request is counted against the address of the peer, which
	// behind an unlisted proxy is one address for every client.
	PasswordHeaderRequireTrustedProxy = EnvVariable{
		Name:           "PASSWORD_HEADER_REQUIRE_TRUSTED_PROXY",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	UserHeaderName = EnvVariable{
		Name:           "USER_HEADER_NAME",
		Required:       false,
		DefaultValue:   "X-Forwarded-User",
		PossibleValues: []string{"*"},
		Validator:      ValidateNotEmptyString,
	}

	TrustedProxies = EnvVariable{
		Name:           "TRUSTED_PROXIES",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"127.0.0.1,10.0.0.0/8"},
		Validator:      ValidateIPOrCIDRList,
	}

	ProxyHeader = EnvVariable{
		Name:           "PROXY_HEADER",
		Required:       false,
		DefaultValue:   "X-Forwarded-For",
		PossibleValues: []string{"X-Forwarded-For", "CF-Connecting-IP"},
		Validator:      ValidateNotEmptyString,
	}

	CookieDomain = EnvVariable{
		Name:           "COOKIE_DOMAIN",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny, // Empty value is also valid (means not setting domain)
	}

	CookieSecure = EnvVariable{
		Name:           "COOKIE_SECURE",
		Required:       false,
		DefaultValue:   "true",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	CallbackAllowedHosts = EnvVariable{
		Name:           "CALLBACK_ALLOWED_HOSTS",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"app.example.com,admin.example.com"},
		Validator:      ValidateAny,
	}

	SessionExchangeSecret = EnvVariable{
		Name:           "SESSION_EXCHANGE_SECRET",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"at least 32 random characters"},
		Validator:      ValidateAny,
		Sensitive:      true,
	}

	SessionExchangeRedirectPath = EnvVariable{
		Name:           "SESSION_EXCHANGE_REDIRECT_PATH",
		DefaultValue:   "/",
		PossibleValues: []string{"absolute same-origin path without query or fragment"},
		Validator:      ValidateSessionExchangeRedirectPath,
	}

	Language = EnvVariable{
		Name:           "LANGUAGE",
		Required:       false,
		DefaultValue:   "en",
		PossibleValues: []string{"en", "zh", "fr", "it", "ja", "de", "ko"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	// Port is the service listening port, as a number or ":number". When empty
	// the server listens on ":80", which an unprivileged process cannot bind on
	// Linux; the container images therefore set PORT=8080.
	Port = EnvVariable{
		Name:           "PORT",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	WardenURL = EnvVariable{
		Name:           "WARDEN_URL",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	WardenAPIKey = EnvVariable{
		Name:           "WARDEN_API_KEY",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
		Sensitive:      true,
	}

	WardenHMACKeyID = EnvVariable{
		Name: "WARDEN_HMAC_KEY_ID", PossibleValues: []string{"*"}, Validator: ValidateAny,
	}
	WardenHMACSecret = EnvVariable{
		Name: "WARDEN_HMAC_SECRET", PossibleValues: []string{"*"}, Validator: ValidateAny, Sensitive: true,
	}
	// WardenHMACAudience names the Warden instance that signed requests are
	// meant for. When set, requests carry signature version v3 and the Warden
	// server must list the same name in WARDEN_HMAC_AUDIENCES. Empty keeps v2.
	WardenHMACAudience = EnvVariable{
		Name: "WARDEN_HMAC_AUDIENCE", PossibleValues: []string{"*"}, Validator: ValidateAny,
	}
	WardenTLSCACertFile = EnvVariable{
		Name: "WARDEN_TLS_CA_CERT_FILE", PossibleValues: []string{"*"}, Validator: ValidateAny,
	}
	WardenTLSClientCert = EnvVariable{
		Name: "WARDEN_TLS_CLIENT_CERT_FILE", PossibleValues: []string{"*"}, Validator: ValidateAny,
	}
	WardenTLSClientKey = EnvVariable{
		Name: "WARDEN_TLS_CLIENT_KEY_FILE", PossibleValues: []string{"*"}, Validator: ValidateAny, Sensitive: true,
	}
	WardenTLSServerName = EnvVariable{
		Name: "WARDEN_TLS_SERVER_NAME", PossibleValues: []string{"*"}, Validator: ValidateAny,
	}

	WardenEnabled = EnvVariable{
		Name:           "WARDEN_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	HeaderAuthEnabled = EnvVariable{
		Name:           "HEADER_AUTH_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	HeaderAuthSharedSecret = EnvVariable{
		Name:           "HEADER_AUTH_SHARED_SECRET",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
		Sensitive:      true,
	}

	HeaderAuthSecretHeader = EnvVariable{
		Name:           "HEADER_AUTH_SECRET_HEADER",
		Required:       false,
		DefaultValue:   "X-Stargate-Header-Auth",
		PossibleValues: []string{"*"},
		Validator:      ValidateNotEmptyString,
	}

	// WardenCacheTTL is accepted and validated for compatibility. The Warden
	// client uses it only for its user-list cache, which Stargate never reads:
	// every lookup here is a per-identifier request and is not cached.
	WardenCacheTTL = EnvVariable{
		Name:           "WARDEN_CACHE_TTL",
		Required:       false,
		DefaultValue:   "300",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	HeraldURL = EnvVariable{
		Name:           "HERALD_URL",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	HeraldAPIKey = EnvVariable{
		Name:           "HERALD_API_KEY",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
		Sensitive:      true,
	}

	HeraldEnabled = EnvVariable{
		Name:           "HERALD_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	HeraldHMACSecret = EnvVariable{
		Name:           "HERALD_HMAC_SECRET",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny, // Empty value is also valid (means using API key instead)
		Sensitive:      true,
	}

	HeraldHMACKeyID = EnvVariable{
		Name:           "HERALD_HMAC_KEY_ID",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// HeraldClientIPHeader names the request header that carries the end-user
	// address to Herald. Empty sends no header.
	HeraldClientIPHeader = EnvVariable{
		Name:           "HERALD_CLIENT_IP_HEADER",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	HeraldTLSCACertFile = EnvVariable{
		Name:           "HERALD_TLS_CA_CERT_FILE",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	HeraldTLSClientCert = EnvVariable{
		Name:           "HERALD_TLS_CLIENT_CERT_FILE",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	HeraldTLSClientKey = EnvVariable{
		Name:           "HERALD_TLS_CLIENT_KEY_FILE",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	HeraldTLSServerName = EnvVariable{
		Name:           "HERALD_TLS_SERVER_NAME",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// Herald TOTP (per-user 2FA): when enabled, Stargate uses Herald client for TOTP (Herald proxies to herald-totp)
	HeraldTOTPEnabled = EnvVariable{
		Name:           "HERALD_TOTP_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	SessionStorageEnabled = EnvVariable{
		Name:           "SESSION_STORAGE_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	SessionStorageRedisAddr = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_ADDR",
		Required:       false,
		DefaultValue:   "localhost:6379",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	SessionStorageRedisPassword = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_PASSWORD",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
		Sensitive:      true,
	}

	SessionStorageRedisDB = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_DB",
		Required:       false,
		DefaultValue:   "0",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	SessionStorageRedisKeyPrefix = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_KEY_PREFIX",
		Required:       false,
		DefaultValue:   "stargate:session:",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// SessionStorageRedisUsername is the Redis ACL user. Empty selects the
	// default user, which is what a password-only Redis expects.
	SessionStorageRedisUsername = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_USERNAME",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// SessionStorageRedisTLSEnabled makes the Redis connection use TLS and
	// verify the server certificate.
	SessionStorageRedisTLSEnabled = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_TLS_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	SessionStorageRedisTLSCACertFile = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_TLS_CA_CERT_FILE",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	SessionStorageRedisTLSServerName = EnvVariable{
		Name:           "SESSION_STORAGE_REDIS_TLS_SERVER_NAME",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	AuditLogEnabled = EnvVariable{
		Name:           "AUDIT_LOG_ENABLED",
		Required:       false,
		DefaultValue:   "true",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	AuditLogFormat = EnvVariable{
		Name:           "AUDIT_LOG_FORMAT",
		Required:       false,
		DefaultValue:   "json",
		PossibleValues: []string{"json", "text"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	StepUpEnabled = EnvVariable{
		Name:           "STEP_UP_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	StepUpPaths = EnvVariable{
		Name:           "STEP_UP_PATHS",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// OpenTelemetry config
	OTLPEnabled = EnvVariable{
		Name:           "OTLP_ENABLED",
		Required:       false,
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	OTLPEndpoint = EnvVariable{
		Name:           "OTLP_ENDPOINT",
		Required:       false,
		DefaultValue:   "",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// Source freshness is opt-in until every Warden instance supports metadata v1.
	WardenSourceMaxAge = EnvVariable{
		Name: "WARDEN_SOURCE_MAX_AGE", DefaultValue: "0s",
		PossibleValues: []string{"0s (compatibility) or a positive duration"}, Validator: ValidateAny,
	}
	WardenSourceClockSkew = EnvVariable{
		Name: "WARDEN_SOURCE_CLOCK_SKEW", DefaultValue: "0s",
		PossibleValues: []string{"a non-negative duration smaller than WARDEN_SOURCE_MAX_AGE"}, Validator: ValidateAny,
	}
	MetricsAPIKey = EnvVariable{
		Name: "METRICS_API_KEY", DefaultValue: "", Sensitive: true,
		PossibleValues: []string{"at least 32 bytes; empty disables metrics access"}, Validator: ValidateAny,
	}

	// Auth refresh config
	AuthRefreshEnabled = EnvVariable{
		Name:           "AUTH_REFRESH_ENABLED",
		Required:       false,
		DefaultValue:   "true",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	AuthRefreshInterval = EnvVariable{
		Name:           "AUTH_REFRESH_INTERVAL",
		Required:       false,
		DefaultValue:   "5m",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// RequestContextTimeout bounds request-scoped work, including Warden and
	// Herald calls. Fiber/fasthttp does not provide per-request cancellation on
	// ordinary client disconnects, so this deadline is the reliable cancellation
	// boundary propagated to upstream providers.
	RequestContextTimeout = EnvVariable{
		Name:           "REQUEST_CONTEXT_TIMEOUT",
		Required:       false,
		DefaultValue:   "10s",
		PossibleValues: []string{"*"},
		Validator:      ValidateAny,
	}

	// Rate limiting. State is shared through the session Redis when
	// SESSION_STORAGE_ENABLED=true, so a multi-replica deployment enforces one
	// quota instead of one quota per replica. A limit of 0 disables that quota.
	RateLimitLoginMax = EnvVariable{
		Name:           "RATE_LIMIT_LOGIN_MAX",
		Required:       false,
		DefaultValue:   strconv.Itoa(DefaultRateLimitLoginMax),
		PossibleValues: []string{"0 (disabled) or a positive integer"},
		Validator:      ValidateAny,
	}

	RateLimitVerificationMax = EnvVariable{
		Name:           "RATE_LIMIT_VERIFICATION_MAX",
		Required:       false,
		DefaultValue:   strconv.Itoa(DefaultRateLimitVerificationMax),
		PossibleValues: []string{"0 (disabled) or a positive integer"},
		Validator:      ValidateAny,
	}

	RateLimitWindow = EnvVariable{
		Name:           "RATE_LIMIT_WINDOW",
		Required:       false,
		DefaultValue:   DefaultRateLimitWindow.String(),
		PossibleValues: []string{"1m", "30s", "5m"},
		Validator:      ValidateAny,
	}

	// Login channel toggles: when false, SMS or email verification code login is disabled
	LoginSMSEnabled = EnvVariable{
		Name:           "LOGIN_SMS_ENABLED",
		Required:       false,
		DefaultValue:   "true",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	LoginEmailEnabled = EnvVariable{
		Name:           "LOGIN_EMAIL_ENABLED",
		Required:       false,
		DefaultValue:   "true",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}
	// Opt-in: work-IM login requires an explicit trusted directory userid.
	LoginDingtalkRequireUserID = EnvVariable{
		Name:           "LOGIN_DINGTALK_REQUIRE_USERID",
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	// Opt-in: POST /_send_verify_code and Warden sign-in through POST /_login
	// answer with the same status, headers and body whether or not the
	// identifier is on the allow list. Response time is not equalized.
	LoginUniformResponses = EnvVariable{
		Name:           "LOGIN_UNIFORM_RESPONSES",
		DefaultValue:   "false",
		PossibleValues: []string{"true", "false"},
		Validator:      ValidateCaseInsensitivePossibleValues,
	}

	// LoginUniformResendCooldown is the per-identifier resend window that
	// uniform mode enforces before any lookup. It must be at least Herald's
	// RESEND_COOLDOWN.
	LoginUniformResendCooldown = EnvVariable{
		Name:           "LOGIN_UNIFORM_RESEND_COOLDOWN",
		DefaultValue:   "60s",
		PossibleValues: []string{"a duration of at least 1s"},
		Validator:      ValidateUniformResendCooldown,
	}
)

// warnEmptyTrustedProxies reports what an empty TRUSTED_PROXIES means behind a
// reverse proxy. Forwarded headers are then ignored, which is correct for a
// directly exposed deployment. Behind a proxy it has three effects: Stargate
// does not learn the original host and scheme, so the login redirect from
// /_auth carries no callback and is built with http://; every client is
// attributed to the proxy and shares a single rate-limit quota; and when the
// proxy terminates HTTPS, the browser's https:// Origin does not match the
// http:// request Stargate received, so the same-origin check rejects sign-in.
func warnEmptyTrustedProxies() {
	if strings.TrimSpace(TrustedProxies.Value) != "" {
		return
	}
	log.Warn().Msg("TRUSTED_PROXIES is empty: X-Forwarded-Host, X-Forwarded-Proto and the client-IP header are ignored. Behind a reverse proxy the login redirect from /_auth then loses its callback and uses http://, so users are not returned to the application after sign-in, and every client shares one rate-limit quota. Behind a proxy that terminates HTTPS, sign-in and every other POST from the browser are also rejected with 403 \"cross-site request rejected\". Set TRUSTED_PROXIES to the reverse-proxy source IPs or CIDRs.")
}

// warnSharedPasswordHeaderQuota reports Stargate-Password authentication
// without TRUSTED_PROXIES. Failed header attempts on /_auth are counted per
// client address. With no trusted proxy every request is attributed to the
// peer, which behind a reverse proxy is the proxy itself, so all clients share
// one failure quota and any one of them can use it up for the others.
func warnSharedPasswordHeaderQuota() {
	if !PasswordHeaderAuthEnabled.ToBool() || strings.TrimSpace(TrustedProxies.Value) != "" {
		return
	}
	if RateLimitLoginMax.ToInt(DefaultRateLimitLoginMax) <= 0 {
		return
	}
	log.Warn().Msg("PASSWORD_HEADER_AUTH_ENABLED is true and TRUSTED_PROXIES is empty: behind a reverse proxy the Stargate-Password failure quota (RATE_LIMIT_LOGIN_MAX) is shared by every client behind that proxy, so one client that sends wrong values can use it up and requests with the header are then answered 429 for all of them, correct password included, until the window ends. Set TRUSTED_PROXIES to the reverse-proxy source IPs or CIDRs.")
}

// ignoredSessionRedisSettings returns the SESSION_STORAGE_REDIS_* variables
// that are set to something other than their default while
// SESSION_STORAGE_ENABLED is false. Stargate then keeps sessions in memory and
// never connects to Redis, so none of them has an effect.
func ignoredSessionRedisSettings() []string {
	if SessionStorageEnabled.ToBool() {
		return nil
	}
	var ignored []string
	for _, variable := range []*EnvVariable{
		&SessionStorageRedisAddr, &SessionStorageRedisPassword, &SessionStorageRedisDB,
		&SessionStorageRedisKeyPrefix, &SessionStorageRedisUsername, &SessionStorageRedisTLSEnabled,
		&SessionStorageRedisTLSCACertFile, &SessionStorageRedisTLSServerName,
	} {
		if variable.Value != variable.DefaultValue {
			ignored = append(ignored, variable.Name)
		}
	}
	return ignored
}

// warnIgnoredSessionRedisSettings reports Redis settings without
// SESSION_STORAGE_ENABLED=true. The settings are accepted, and logged as
// loaded, while sessions and rate-limit counters stay in the memory of each
// process: they are lost on restart and not shared between replicas.
func warnIgnoredSessionRedisSettings() {
	ignored := ignoredSessionRedisSettings()
	if len(ignored) == 0 {
		return
	}
	log.Warn().Strs("ignored", ignored).Msg("Redis session settings are set but SESSION_STORAGE_ENABLED is not true: they are ignored, and sessions and rate-limit counters are kept in memory, per process. Set SESSION_STORAGE_ENABLED=true to use Redis.")
}

// PublishedDemoSessionExchangeSecret is the value shipped in the repository's
// docker-compose.yml, start-local.sh and deployment examples. It is public, so
// it must never protect an HTTPS deployment.
const PublishedDemoSessionExchangeSecret = "local-development-session-secret-change-me"

// PublishedDemoPasswords are the plaintext passwords shipped in the
// repository's docker-compose.yml and deployment examples. They are public, so
// they must never protect an HTTPS deployment.
var PublishedDemoPasswords = []string{"test1234", "test1337"}

// usesPublishedDemoPassword reports whether PASSWORDS lists one of the
// published demo passwords with the plaintext algorithm.
func usesPublishedDemoPassword() bool {
	algorithm, passwords, ok := ParsePasswords(Passwords.Value)
	if !ok || algorithm != "plaintext" {
		return false
	}
	for _, password := range passwords {
		for _, demo := range PublishedDemoPasswords {
			if password == demo {
				return true
			}
		}
	}
	return false
}

// warnPlaintextPasswords reports PASSWORDS stored with the plaintext algorithm
// in an HTTPS deployment. It stays a warning because existing deployments rely
// on it; bcrypt keeps the password out of the process environment.
func warnPlaintextPasswords() {
	if !CookieSecure.ToBool() {
		return
	}
	if algorithm, _, ok := ParsePasswords(Passwords.Value); ok && algorithm == "plaintext" {
		log.Warn().Msg("PASSWORDS uses the plaintext algorithm while COOKIE_SECURE is true: plaintext is intended for local development. Use bcrypt for production deployments.")
	}
}

// warnSharedPasswordStepUp reports a deployment in which step-up can still be
// passed with the shared password. Warden sessions must present a per-user
// proof, but a session created by the PASSWORDS login keeps that password as
// its only factor, so anyone who holds it can sign in and pass step-up.
func warnSharedPasswordStepUp() {
	if StepUpEnabled.ToBool() && WardenEnabled.ToBool() && HeraldEnabled.ToBool() && Passwords.Value != "" {
		log.Warn().Msg("STEP_UP_ENABLED with WARDEN_ENABLED and PASSWORDS: sessions created with the shared password still pass step-up with that password. Remove PASSWORDS to require a per-user proof for every session.")
	}
}

// warnPlaintextServiceURLs reports an enabled Warden or Herald integration that
// is reached over http:// while it authenticates with a key or HMAC secret.
// An API key is then sent in clear text with every request. HMAC keeps the
// secret itself off the wire, but directory records and verification codes
// are still readable and replayable inside the signature window. This is
// acceptable only on a private network, so it stays a warning.
func warnPlaintextServiceURLs() {
	for _, service := range []struct {
		name    string
		enabled bool
		url     string
		keyed   bool
	}{
		{"WARDEN_URL", WardenEnabled.ToBool(), WardenURL.Value, WardenAPIKey.Value != "" || WardenHMACSecret.Value != ""},
		{"HERALD_URL", HeraldEnabled.ToBool(), HeraldURL.Value, HeraldAPIKey.Value != "" || HeraldHMACSecret.Value != ""},
	} {
		if service.enabled && service.keyed && strings.HasPrefix(strings.ToLower(service.url), "http://") {
			log.Warn().Str("name", service.name).Msg("Service URL uses http:// while an API key or HMAC secret is configured: an API key and all request and response data cross the network unencrypted. Use https:// unless the connection stays on a private network.")
		}
	}
}

// warnUniformResponses reports the configurations in which
// LOGIN_UNIFORM_RESPONSES does less than an operator may expect.
func warnUniformResponses() {
	if !LoginUniformResponses.ToBool() {
		return
	}
	if !WardenEnabled.ToBool() || !HeraldEnabled.ToBool() {
		log.Warn().Msg("LOGIN_UNIFORM_RESPONSES is true but WARDEN_ENABLED or HERALD_ENABLED is false: uniform responses concern Warden sign-in through Herald, which this deployment does not offer. Requests with auth_method=warden are refused with the same error for every identifier.")
		return
	}
	if Debug.ToBool() && !CookieSecure.ToBool() {
		log.Warn().Msg("LOGIN_UNIFORM_RESPONSES is true while DEBUG is true and COOKIE_SECURE is false: debug_code is never returned in uniform mode.")
	}
	// Without the header Herald sees every user at Stargate's address. One
	// client can then use up the per-IP limit for all of them, and uniform
	// mode does not report the sends that Herald refuses.
	if strings.TrimSpace(HeraldClientIPHeader.Value) == "" {
		log.Warn().Msg("LOGIN_UNIFORM_RESPONSES is true and HERALD_CLIENT_IP_HEADER is empty: Herald counts RATE_LIMIT_PER_IP against Stargate's address for all users, and a send that Herald refuses is still shown as sent. Set HERALD_CLIENT_IP_HEADER together with HERALD_TRUSTED_PROXY_HEADER and HERALD_TRUSTED_PROXIES on Herald.")
	}
}

func Initialize(l *logger.Logger) error {
	log = l

	for _, validate := range []func() error{initializeLanguage, loadConfiguration, validatePasswordSettings, validateStepUpSettings, validateServiceSettings, validateHeaderAuthentication, validateStrictSettings} {
		if err := validate(); err != nil {
			return err
		}
	}

	// Log language setting
	if Language.Value != "" {
		log.Info().Str("name", Language.Name).Str("value", Language.Value).Msg("Config loaded")
	}

	warnEmptyTrustedProxies()
	warnSharedPasswordHeaderQuota()
	warnPlaintextPasswords()
	warnSharedPasswordStepUp()
	warnUniformResponses()
	warnPlaintextServiceURLs()
	warnIgnoredSessionRedisSettings()

	// Initialize step-up matcher after configuration is loaded
	InitStepUpMatcher()

	return nil
}

func initializeLanguage() error {
	// First, initialize language setting (before other validations that might use i18n)
	if err := Language.Validate(); err != nil {
		return err
	}
	lang := strings.ToLower(Language.Value)
	switch lang {
	case "zh":
		i18n.SetLanguage(i18n.LangZH)
	case "fr":
		i18n.SetLanguage(i18n.LangFR)
	case "it":
		i18n.SetLanguage(i18n.LangIT)
	case "ja":
		i18n.SetLanguage(i18n.LangJA)
	case "de":
		i18n.SetLanguage(i18n.LangDE)
	case "ko":
		i18n.SetLanguage(i18n.LangKO)
	default:
		i18n.SetLanguage(i18n.LangEN)
	}

	return nil
}

func loadConfiguration() error {
	for _, name := range []string{"WARDEN_OTP_ENABLED", "WARDEN_OTP_SECRET_KEY"} {
		if _, configured := os.LookupEnv(name); configured {
			return fmt.Errorf("%s has been removed; use Herald-backed TOTP with HERALD_TOTP_ENABLED", name)
		}
	}

	// Then validate all other configuration variables
	var envVariables = []*EnvVariable{&Debug, &AuthHost, &ThemeDir, &ThemeSafeMode, &LoginPageTitle, &LoginPageFooterText, &LoginSupportURL, &Passwords, &PasswordHeaderAuthEnabled, &PasswordHeaderRequireTrustedProxy, &UserHeaderName, &TrustedProxies, &ProxyHeader, &CookieDomain, &CookieSecure, &CallbackAllowedHosts, &SessionExchangeSecret, &SessionExchangeRedirectPath, &Language, &Port, &WardenURL, &WardenAPIKey, &WardenHMACKeyID, &WardenHMACSecret, &WardenHMACAudience, &WardenTLSCACertFile, &WardenTLSClientCert, &WardenTLSClientKey, &WardenTLSServerName, &WardenEnabled, &HeaderAuthEnabled, &HeaderAuthSharedSecret, &HeaderAuthSecretHeader, &WardenCacheTTL, &WardenSourceMaxAge, &WardenSourceClockSkew, &MetricsAPIKey, &HeraldURL, &HeraldAPIKey, &HeraldEnabled, &HeraldHMACSecret, &HeraldHMACKeyID, &HeraldClientIPHeader, &HeraldTLSCACertFile, &HeraldTLSClientCert, &HeraldTLSClientKey, &HeraldTLSServerName, &HeraldTOTPEnabled, &SessionStorageEnabled, &SessionStorageRedisAddr, &SessionStorageRedisPassword, &SessionStorageRedisDB, &SessionStorageRedisKeyPrefix, &SessionStorageRedisUsername, &SessionStorageRedisTLSEnabled, &SessionStorageRedisTLSCACertFile, &SessionStorageRedisTLSServerName, &AuditLogEnabled, &AuditLogFormat, &StepUpEnabled, &StepUpPaths, &OTLPEnabled, &OTLPEndpoint, &AuthRefreshEnabled, &AuthRefreshInterval, &RequestContextTimeout, &RateLimitLoginMax, &RateLimitVerificationMax, &RateLimitWindow, &LoginSMSEnabled, &LoginEmailEnabled, &LoginDingtalkRequireUserID, &LoginUniformResponses, &LoginUniformResendCooldown}

	for _, variable := range envVariables {
		err := variable.Validate()
		if err != nil {
			return err
		}

		// Only log non-empty configuration items
		if variable.Value != "" {
			if variable.Sensitive {
				log.Info().Str("name", variable.Name).Bool("configured", true).Msg("Config loaded")
			} else {
				log.Info().Str("name", variable.Name).Str("value", variable.Value).Msg("Config loaded")
			}
		}
	}

	return nil
}

func validatePasswordSettings() error {
	if err := validateSessionExchangeSecret(); err != nil {
		return err
	}

	// The demo passwords are published like the demo secret. Other plaintext
	// passwords keep the startup warning below.
	if CookieSecure.ToBool() && usesPublishedDemoPassword() {
		return NewRuleError(Passwords.Name, "must not contain the published demo passwords when COOKIE_SECURE is true; choose your own and store them with bcrypt", Passwords.PossibleValues)
	}

	// PASSWORDS is required when not using Warden (password-only mode). When WardenEnabled=true, pure Warden deployment may omit PASSWORDS.
	if !WardenEnabled.ToBool() && Passwords.Value == "" {
		return NewRequiredError(Passwords.Name, Passwords.PossibleValues)
	}
	if PasswordHeaderAuthEnabled.ToBool() && Passwords.Value == "" {
		return NewRuleError(PasswordHeaderAuthEnabled.Name, "requires PASSWORDS", PasswordHeaderAuthEnabled.PossibleValues)
	}
	// With no trusted proxy every header request would be refused at run
	// time. Refuse to start instead, so the missing setting is found at once.
	if PasswordHeaderAuthEnabled.ToBool() && PasswordHeaderRequireTrustedProxy.ToBool() && strings.TrimSpace(TrustedProxies.Value) == "" {
		return NewRuleError(TrustedProxies.Name, "must identify the proxies allowed to provide the client address when PASSWORD_HEADER_REQUIRE_TRUSTED_PROXY is true", TrustedProxies.PossibleValues)
	}
	// Step-up needs a proof for every session: Warden sessions use Herald,
	// shared-password sessions use PASSWORDS.
	if StepUpEnabled.ToBool() && Passwords.Value == "" && !HeraldEnabled.ToBool() {
		return NewRuleError(StepUpEnabled.Name, "requires PASSWORDS or HERALD_ENABLED=true for re-authentication", StepUpEnabled.PossibleValues)
	}
	return nil
}

func validateStepUpSettings() error {
	if StepUpEnabled.ToBool() && strings.TrimSpace(StepUpPaths.Value) == "" {
		return NewRuleError(StepUpPaths.Name, "must contain at least one protected path when step-up is enabled", StepUpPaths.PossibleValues)
	}
	if StepUpEnabled.ToBool() {
		usablePatterns := 0
		for _, pattern := range strings.Split(StepUpPaths.Value, ",") {
			if strings.TrimSpace(pattern) == "" {
				continue
			}
			usablePatterns++
			if !ValidStepUpPathPattern(pattern) {
				return NewRuleError(StepUpPaths.Name, "must contain only local absolute path patterns without control characters, fragments, backslashes, or dot segments", StepUpPaths.PossibleValues)
			}
		}
		if usablePatterns == 0 {
			return NewRuleError(StepUpPaths.Name, "must contain at least one usable protected path", StepUpPaths.PossibleValues)
		}
	}
	if StepUpEnabled.ToBool() && strings.TrimSpace(TrustedProxies.Value) == "" {
		return NewRuleError(TrustedProxies.Name, "must identify the proxies allowed to provide the original request URI when step-up is enabled", TrustedProxies.PossibleValues)
	}
	return nil
}

func validateServiceSettings() error {
	if WardenEnabled.ToBool() {
		if strings.TrimSpace(WardenURL.Value) == "" {
			return NewRequiredError(WardenURL.Name, WardenURL.PossibleValues)
		}
	}
	if (WardenHMACKeyID.Value == "") != (WardenHMACSecret.Value == "") {
		return NewRuleError(WardenHMACSecret.Name, "HMAC key ID and secret must be configured together", WardenHMACSecret.PossibleValues)
	}
	if err := validateWardenHMACAudience(); err != nil {
		return err
	}
	if (WardenTLSClientCert.Value == "") != (WardenTLSClientKey.Value == "") {
		return NewRuleError(WardenTLSClientCert.Name, "client certificate and key must be configured together", WardenTLSClientCert.PossibleValues)
	}
	return validateHeraldSettings()
}

// validateWardenHMACAudience normalizes WARDEN_HMAC_AUDIENCE the way the
// Warden SDK and server do (surrounding space removed, lower case) and applies
// the SDK's rules, so that a wrong value is reported with the names of the
// settings involved.
func validateWardenHMACAudience() error {
	WardenHMACAudience.Value = strings.ToLower(strings.TrimSpace(WardenHMACAudience.Value))
	audience := WardenHMACAudience.Value
	if audience == "" {
		return nil
	}
	if strings.TrimSpace(WardenHMACKeyID.Value) == "" || strings.TrimSpace(WardenHMACSecret.Value) == "" {
		return NewRuleError(WardenHMACAudience.Name, "requires WARDEN_HMAC_KEY_ID and WARDEN_HMAC_SECRET", WardenHMACAudience.PossibleValues)
	}
	if len(audience) > 255 || strings.ContainsFunc(audience, func(r rune) bool { return r <= ' ' || r > '~' || r == ',' }) {
		return NewRuleError(WardenHMACAudience.Name, "must be 1 to 255 printable ASCII characters without spaces or commas", WardenHMACAudience.PossibleValues)
	}
	return nil
}

func validateHeaderAuthentication() error {
	if HeaderAuthEnabled.ToBool() {
		if !WardenEnabled.ToBool() {
			return NewRuleError(HeaderAuthEnabled.Name, "requires WARDEN_ENABLED=true", HeaderAuthEnabled.PossibleValues)
		}
		if strings.TrimSpace(HeaderAuthSharedSecret.Value) == "" {
			return NewRequiredError(HeaderAuthSharedSecret.Name, HeaderAuthSharedSecret.PossibleValues)
		}
	}

	return nil
}

func validateHeraldSettings() error {
	if HeraldEnabled.ToBool() && !WardenEnabled.ToBool() {
		return NewRuleError(HeraldEnabled.Name, "requires WARDEN_ENABLED=true to resolve authenticated users", HeraldEnabled.PossibleValues)
	}
	if HeraldEnabled.ToBool() {
		if strings.TrimSpace(HeraldURL.Value) == "" {
			return NewRequiredError(HeraldURL.Name, HeraldURL.PossibleValues)
		}
	}
	if HeraldTOTPEnabled.ToBool() && !HeraldEnabled.ToBool() {
		return NewRuleError(HeraldTOTPEnabled.Name, "requires HERALD_ENABLED=true", HeraldTOTPEnabled.PossibleValues)
	}
	if WardenEnabled.ToBool() && Passwords.Value == "" && !HeraldEnabled.ToBool() && !HeaderAuthEnabled.ToBool() {
		return NewRuleError(WardenEnabled.Name, "requires PASSWORDS or an enabled Herald/header authentication path", WardenEnabled.PossibleValues)
	}
	if (HeraldTLSClientCert.Value == "") != (HeraldTLSClientKey.Value == "") {
		return NewRuleError(HeraldTLSClientCert.Name, "client certificate and key must be configured together", HeraldTLSClientCert.PossibleValues)
	}
	return nil
}

func validateSessionExchangeSecret() error {
	if SessionExchangeSecret.Value != "" && len(SessionExchangeSecret.Value) < 32 {
		return NewRuleError(SessionExchangeSecret.Name, "must contain at least 32 characters", SessionExchangeSecret.PossibleValues)
	}
	// The demo secret is published in this repository. It stays usable for the
	// local HTTP demo (COOKIE_SECURE=false) and is refused anywhere else.
	if CookieSecure.ToBool() && strings.TrimSpace(SessionExchangeSecret.Value) == PublishedDemoSessionExchangeSecret {
		return NewRuleError(SessionExchangeSecret.Name, "must not be the published demo value when COOKIE_SECURE is true; generate at least 32 random characters", SessionExchangeSecret.PossibleValues)
	}
	return nil
}
