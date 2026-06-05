package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port    string
	AppEnv  string
	DB      DBConfig
	JWT     JWTConfig
	OSM     OSMConfig
	SMTP    SMTPConfig
}

type DBConfig struct{ Host, Port, User, Password, Name, SSLMode string }
type JWTConfig struct {
	Secret        string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
}
type OSMConfig struct{ NominatimURL, OSRMURL string }
type SMTPConfig struct {
	Host, User, Pass, FromEmail string
	Port                        int
}

func Load() *Config {
	ae, _ := time.ParseDuration(env("JWT_ACCESS_EXPIRE", "15m"))
	re, _ := time.ParseDuration(env("JWT_REFRESH_EXPIRE", "720h"))
	sp, _ := strconv.Atoi(env("SMTP_PORT", "587"))
	return &Config{
		Port: env("PORT", "8080"), AppEnv: env("APP_ENV", "development"),
		DB:  DBConfig{Host: env("DB_HOST", "localhost"), Port: env("DB_PORT", "5432"), User: env("DB_USER", "postgres"), Password: env("DB_PASSWORD", "password"), Name: env("DB_NAME", "mr_travel"), SSLMode: env("DB_SSL_MODE", "disable")},
		JWT: JWTConfig{Secret: env("JWT_SECRET", "change-me"), AccessExpire: ae, RefreshExpire: re},
		OSM: OSMConfig{NominatimURL: env("NOMINATIM_URL", "https://nominatim.openstreetmap.org"), OSRMURL: env("OSRM_URL", "https://router.project-osrm.org")},
		SMTP: SMTPConfig{Host: env("SMTP_HOST", ""), Port: sp, User: env("SMTP_USER", ""), Pass: env("SMTP_PASS", ""), FromEmail: env("FROM_EMAIL", "noreply@mr-travel.app")},
	}
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" { return v }
	return d
}
