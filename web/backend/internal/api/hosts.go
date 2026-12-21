package api

import (
	"errors"
	"net/url"
	"slices"
	"strings"
)

// Halaman login yang umum dipakai Google Form, Moodle, dan LMS kampus.
var loginHosts = []string{
	"accounts.google.com", "accounts.google.co.id", "accounts.youtube.com",
	"login.microsoftonline.com", "login.live.com",
}

func parseExamURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || len(raw) > 2000 {
		return nil, errors.New("URL ujian harus lengkap, contoh: https://forms.gle/abc")
	}
	return u, nil
}

// normalizeHosts menerima domain atau URL dan mengembalikan nama host saja.
func normalizeHosts(in []string) ([]string, error) {
	out := []string{}
	for _, h := range in {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" {
			continue
		}
		if !strings.Contains(h, "://") {
			h = "https://" + h
		}
		u, err := url.Parse(h)
		if err != nil || !strings.Contains(u.Hostname(), ".") {
			return nil, errors.New("Domain tambahan tidak valid: " + strings.TrimPrefix(h, "https://"))
		}
		if !slices.Contains(out, u.Hostname()) {
			out = append(out, u.Hostname())
		}
	}
	if len(out) > 20 {
		return nil, errors.New("Domain tambahan maksimal 20")
	}
	return out, nil
}

// allowedHosts adalah daftar domain (beserta subdomainnya) yang boleh dibuka
// siswa. Aplikasi desktop dan mobile hanya mencocokkan daftar ini.
func allowedHosts(examURL string, extra []string) []string {
	out := []string{}
	add := func(h string) {
		if h != "" && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	if u, err := url.Parse(examURL); err == nil {
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		add(host)
		if host == "forms.gle" {
			add("docs.google.com")
		}
	}
	for _, h := range extra {
		add(h)
	}
	for _, h := range loginHosts {
		add(h)
	}
	return out
}
