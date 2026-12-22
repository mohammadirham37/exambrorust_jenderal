// Package config membaca konfigurasi server dari environment.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
)

type Config struct {
	Addr               string
	DatabaseURL        string
	BaseURL            string // alamat publik portal, tanpa garis miring di akhir
	GoogleClientID     string
	GoogleClientSecret string
	DevLogin           bool     // login tanpa Google, hanya untuk pengembangan lokal
	TrustProxy         bool     // percaya X-Forwarded-For dari reverse proxy
	SuperadminEmails   []string // boleh memantau semua proktor
}

func (c Config) GoogleEnabled() bool { return c.GoogleClientID != "" && c.GoogleClientSecret != "" }
func (c Config) IsSuperadmin(email string) bool {
	return slices.Contains(c.SuperadminEmails, strings.ToLower(email))
}
func (c Config) SecureCookies() bool { return strings.HasPrefix(c.BaseURL, "https://") }

func Load() (Config, error) {
	loadDotEnv(".env")
	c := Config{
		Addr:               env("ADDR", ":8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		BaseURL:            strings.TrimRight(env("BASE_URL", "http://localhost:8080"), "/"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		DevLogin:           os.Getenv("DEV_LOGIN") == "true",
		TrustProxy:         os.Getenv("TRUST_PROXY") == "true",
	}
	c.SuperadminEmails = strings.FieldsFunc(strings.ToLower(os.Getenv("SUPERADMIN_EMAILS")),
		func(r rune) bool { return r == ',' || r == ' ' })
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL wajib diisi (lihat .env.example)")
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Host == "" {
		return c, fmt.Errorf("BASE_URL tidak valid: %q", c.BaseURL)
	}
	// DEV_LOGIN membuat siapa pun bisa masuk sebagai email apa pun.
	if h := u.Hostname(); c.DevLogin && h != "localhost" && h != "127.0.0.1" {
		return c, errors.New("DEV_LOGIN=true hanya boleh dipakai bila BASE_URL adalah localhost")
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// loadDotEnv mengisi variabel yang belum ada di environment dari berkas .env.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		k = strings.TrimSpace(k)
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`))
		}
	}
}
