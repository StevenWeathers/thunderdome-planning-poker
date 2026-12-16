package config

import (
	"context"
	"strings"

	"github.com/spf13/viper"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

// InitConfig initializes the application configuration
func InitConfig(logger *otelzap.Logger) Config {
	ctx := context.Background()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	viper.AddConfigPath("/etc/thunderdome/")
	viper.AddConfigPath("$HOME/.config/thunderdome/")
	viper.AddConfigPath(".")

	viper.SetDefault("http.cookie_hashkey", defaultHTTPCookieHashkey)
	viper.SetDefault("http.port", "8080")
	viper.SetDefault("http.secure_cookie", true)
	viper.SetDefault("http.backend_cookie_name", "warriorId")
	viper.SetDefault("http.session_cookie_name", "sessionId")
	viper.SetDefault("http.frontend_cookie_name", "warrior")
	viper.SetDefault("http.auth_state_cookie_name", "authState")
	viper.SetDefault("http.domain", defaultHTTPDomain)
	viper.SetDefault("http.secure_protocol", true)
	viper.SetDefault("http.path_prefix", "")
	viper.SetDefault("http.write_timeout", 5)
	viper.SetDefault("http.read_timeout", 5)
	viper.SetDefault("http.idle_timeout", 30)
	viper.SetDefault("http.read_header_timeout", 2)
	viper.SetDefault("http.websocket_write_wait_sec", 10)
	viper.SetDefault("http.websocket_pong_wait_sec", 60)
	viper.SetDefault("http.websocket_ping_period_sec", 54)
	viper.SetDefault("http.websocket_subdomain", "")
	viper.SetDefault("http.trusted_proxies", defaultHTTPTrustedProxies)

	viper.SetDefault("otel.enabled", false)
	viper.SetDefault("otel.service_name", "thunderdome")
	viper.SetDefault("otel.collector_url", "localhost:4317")
	viper.SetDefault("otel.insecure_mode", false)

	viper.SetDefault("db.host", "db")
	viper.SetDefault("db.port", 5432)
	viper.SetDefault("db.user", defaultDBUser)
	viper.SetDefault("db.pass", defaultDBPass)
	viper.SetDefault("db.name", "thunderdome")
	viper.SetDefault("db.sslmode", "disable")
	viper.SetDefault("db.max_open_conns", 25)
	viper.SetDefault("db.max_idle_conns", 25)
	viper.SetDefault("db.conn_max_lifetime", 5)

	viper.SetDefault("smtp.enabled", true)
	viper.SetDefault("smtp.host", "localhost")
	viper.SetDefault("smtp.port", "25")
	viper.SetDefault("smtp.secure", true)
	viper.SetDefault("smtp.skip_tls_verify", false)
	viper.SetDefault("smtp.sender", "no-reply@thunderdome.dev")
	viper.SetDefault("smtp.user", "")
	viper.SetDefault("smtp.pass", "")
	viper.SetDefault("smtp.auth", "PLAIN")

	viper.SetDefault("config.aes_hashkey", defaultConfigAESHashkey)
	viper.SetDefault("config.allowedPointValues",
		[]string{"0", "1/2", "1", "2", "3", "5", "8", "13", "20", "21", "34", "40", "55", "100", "?", "☕️"})
	viper.SetDefault("config.defaultPointValues",
		[]string{"1", "2", "3", "5", "8", "13", "?"})
	viper.SetDefault("config.show_warrior_rank", false)
	viper.SetDefault("config.avatar_service", "gravatar")
	viper.SetDefault("config.toast_timeout", 1000)
	viper.SetDefault("config.allow_guests", true)
	viper.SetDefault("config.allow_registration", true)
	viper.SetDefault("config.allow_jira_import", true)
	viper.SetDefault("config.allow_csv_import", true)
	viper.SetDefault("config.integrations_block_private_addresses", false)
	viper.SetDefault("config.attachment_max_mb", 10)
	viper.SetDefault("config.project_attachments_max_mb", 500)
	viper.SetDefault("config.invite_resend_max_attempts", 5)
	viper.SetDefault("config.invite_resend_retry_minutes", 15)
	viper.SetDefault("config.invite_resend_batch_size", 10)
	viper.SetDefault("config.item_email_notifications", false)
	viper.SetDefault("config.feedback_post_limit", 5)
	viper.SetDefault("config.feedback_vote_limit", 30)
	viper.SetDefault("config.feedback_honeypot", true)
	viper.SetDefault("config.feedback_form_token", true)
	viper.SetDefault("config.feedback_min_seconds", 3)
	viper.SetDefault("config.feedback_token_max_hours", 24)
	viper.SetDefault("config.feedback_max_links", 0)
	viper.SetDefault("config.feedback_blocked_terms", []string{})
	viper.SetDefault("config.feedback_content_action", "reject")
	viper.SetDefault("config.feedback_duplicate_window_minutes", 0)
	viper.SetDefault("config.feedback_require_login", false)
	viper.SetDefault("config.default_locale", "en")
	viper.SetDefault("config.friendly_ui_verbs", false)
	viper.SetDefault("config.allow_external_api", true)
	viper.SetDefault("config.external_api_verify_required", true)
	viper.SetDefault("config.user_apikey_limit", 5)
	viper.SetDefault("config.show_active_countries", false)
	viper.SetDefault("config.cleanup_battles_days_old", 180)
	viper.SetDefault("config.cleanup_guests_days_old", 180)
	viper.SetDefault("config.cleanup_retros_days_old", 180)
	viper.SetDefault("config.cleanup_storyboards_days_old", 180)
	viper.SetDefault("config.storyboard_history_days", 30)
	viper.SetDefault("config.organizations_enabled", true)
	viper.SetDefault("config.require_teams", false)
	viper.SetDefault("config.subscriptions_enabled", false)
	viper.SetDefault("config.retro_default_template_id", "5c3b4783-82cb-45a4-ac7b-c956c6b4047e")
	viper.SetDefault("config.default_point_average_rounding", "ceil")

	viper.SetDefault("subscription.account_secret", "")
	viper.SetDefault("subscription.webhook_secret", "")
	viper.SetDefault("subscription.manage_link", "https://billing.stripe.com/p/login/5kA5lKeb7eU9bp6cMM")
	viper.SetDefault("subscription.individual.enabled", true)
	viper.SetDefault("subscription.individual.month_price", "5")
	viper.SetDefault("subscription.individual.year_price", "50")
	viper.SetDefault("subscription.individual.month_checkout_link", "https://buy.stripe.com/7sIcP8gdhc3nc6YeUU")
	viper.SetDefault("subscription.individual.year_checkout_link", "https://buy.stripe.com/14kcP8e590kFb2UdQR")
	viper.SetDefault("subscription.team.enabled", true)
	viper.SetDefault("subscription.team.month_price", "20")
	viper.SetDefault("subscription.team.year_price", "200")
	viper.SetDefault("subscription.team.month_checkout_link", "https://buy.stripe.com/28o6qK5yD4AV3As5ks")
	viper.SetDefault("subscription.team.year_checkout_link", "https://buy.stripe.com/aEUg1kaSX4AV7QI14d")
	viper.SetDefault("subscription.organization.enabled", true)
	viper.SetDefault("subscription.organization.month_price", "50")
	viper.SetDefault("subscription.organization.year_price", "500")
	viper.SetDefault("subscription.organization.month_checkout_link", "https://buy.stripe.com/8wM6qK2mr0kF5IA8wC")
	viper.SetDefault("subscription.organization.year_checkout_link", "https://buy.stripe.com/eVa02m2mr7N74EwcMT")

	// where the bytes of images are kept: database, filesystem or s3
	viper.SetDefault("storage.backend", "database")
	viper.SetDefault("storage.filesystem.path", "")
	viper.SetDefault("storage.s3.endpoint", "")
	viper.SetDefault("storage.s3.region", "us-east-1")
	viper.SetDefault("storage.s3.bucket", "")
	viper.SetDefault("storage.s3.access_key", "")
	viper.SetDefault("storage.s3.secret_key", "")
	viper.SetDefault("storage.s3.session_token", "")
	viper.SetDefault("storage.s3.path_style", false)
	viper.SetDefault("storage.s3.prefix", "")

	viper.SetDefault("admin.email", "")

	// feature flags
	viper.SetDefault("feature.poker", true)
	viper.SetDefault("feature.retro", true)
	viper.SetDefault("feature.storyboard", true)
	viper.SetDefault("feature.project", false) // work-in-progress
	viper.SetDefault("feature.health_check", true)
	viper.SetDefault("feature.mcp", true)
	viper.SetDefault("feature.project_image_uploads", false)
	viper.SetDefault("feature.project_attachments", false)
	viper.SetDefault("feature.storyboard_attachments", false)
	viper.SetDefault("feature.project_outbound_webhooks", false)
	viper.SetDefault("feature.wiki", false) // work-in-progress
	viper.SetDefault("feature.wiki_public_links", false)
	viper.SetDefault("feature.wiki_embeds", true)
	viper.SetDefault("feature.wiki_embed_services", []string{})
	viper.SetDefault("feature.project_feedback_portal", true)
	viper.SetDefault("feature.user_avatar_uploads", false)
	viper.SetDefault("feature.logo_uploads", false)
	viper.SetDefault("feature.story_image_import", false)

	viper.SetDefault("auth.method", defaultAuthMethod)
	viper.SetDefault("auth.magic_link.enabled", true)
	viper.SetDefault("auth.magic_link.required", false)
	viper.SetDefault("auth.email_verification.required", false)
	viper.SetDefault("auth.org_sso.enabled", false)
	viper.SetDefault("auth.org_sso.allowed_private_networks", []string{})
	viper.SetDefault("auth.passkey.enabled", true)
	viper.SetDefault("auth.passkey.rp_id", "")
	viper.SetDefault("auth.passkey.rp_name", "Thunderdome")
	viper.SetDefault("auth.passkey.origins", []string{})
	viper.SetDefault("auth.ldap.url", "")
	viper.SetDefault("auth.ldap.use_tls", true)
	viper.SetDefault("auth.ldap.bindname", "")
	viper.SetDefault("auth.ldap.bindpass", "")
	viper.SetDefault("auth.ldap.basedn", "")
	viper.SetDefault("auth.ldap.filter", "(&(objectClass=posixAccount)(mail=%s))")
	viper.SetDefault("auth.ldap.mail_attr", "mail")
	viper.SetDefault("auth.ldap.cn_attr", "cn")
	viper.SetDefault("auth.header.usernameHeader", "Remote-User")
	viper.SetDefault("auth.header.emailHeader", "Remote-Email")
	viper.SetDefault("auth.google.enabled", false)
	viper.SetDefault("auth.google.client_id", "")
	viper.SetDefault("auth.google.client_secret", "")

	// OIDC auth
	viper.SetDefault("auth.oidc.provider_name", "")
	viper.SetDefault("auth.oidc.provider_url", "")
	viper.SetDefault("auth.oidc.client_id", "")
	viper.SetDefault("auth.oidc.client_secret", "")
	viper.SetDefault("auth.oidc.requested_scopes", []string{"openid", "profile", "email"})
	viper.SetDefault("auth.oidc.requested_id_token_claims", []string{})
	viper.SetDefault("auth.oidc.require_verified_email", false)

	// automatically load matching envs
	viper.SetEnvKeyReplacer(strings.NewReplacer(`.`, `_`))
	viper.AutomaticEnv()

	// the following envs are not automatic because they didn't match the key structure
	_ = viper.BindEnv("http.cookie_hashkey", "COOKIE_HASHKEY")
	_ = viper.BindEnv("http.port", "PORT")
	_ = viper.BindEnv("http.secure_cookie", "COOKIE_SECURE")
	_ = viper.BindEnv("http.backend_cookie_name", "SECURE_COOKIE_NAME")
	_ = viper.BindEnv("http.session_cookie_name", "SESSION_COOKIE_NAME")
	_ = viper.BindEnv("http.frontend_cookie_name", "FRONTEND_COOKIE_NAME")
	_ = viper.BindEnv("http.domain", "APP_DOMAIN")
	_ = viper.BindEnv("http.path_prefix", "PATH_PREFIX")
	_ = viper.BindEnv("config.allowedPointValues", "CONFIG_POINTS_ALLOWED")
	_ = viper.BindEnv("config.defaultPointValues", "CONFIG_POINTS_DEFAULT")
	_ = viper.BindEnv("config.show_warrior_rank", "CONFIG_SHOW_RANK")
	_ = viper.BindEnv("auth.header.usernameHeader", "AUTH_HEADER_USERNAME_HEADER")
	_ = viper.BindEnv("auth.header.emailHeader", "AUTH_HEADER_EMAIL_HEADER")

	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			logger.Ctx(ctx).Fatal(err.Error())
		}
	}

	var c Config
	err = viper.Unmarshal(&c)
	if err != nil {
		logger.Ctx(ctx).Fatal(err.Error())
	}

	return c
}
