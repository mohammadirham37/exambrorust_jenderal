// Package api berisi handler HTTP untuk portal proktor dan aplikasi siswa.
package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"

	"exambro/internal/config"
	"exambro/internal/store"
	"exambro/internal/webui"
)

const (
	tokenTTL     = 5 * time.Minute
	syncInterval = 15 * time.Second
	offlineAfter = 60 * time.Second
	sessionTTL   = 14 * 24 * time.Hour
	cookieName   = "exambro_session"
)

type Server struct {
	cfg   config.Config
	store *store.Store
}

func New(cfg config.Config, st *store.Store) http.Handler {
	s := &Server{cfg: cfg, store: st}
	r := chi.NewRouter()
	r.Use(s.realIP, middleware.RequestID, middleware.Recoverer, securityHeaders)

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := st.DB.Ping(r.Context()); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database", "Database tidak dapat dihubungi")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Aplikasi siswa. Satu sekolah biasanya berbagi satu IP publik, jadi batasnya longgar.
	r.Route("/api/client", func(r chi.Router) {
		r.Use(jsonLimits)
		r.With(httprate.LimitByIP(300, time.Minute)).Post("/login", s.clientLogin)
		r.Post("/sync", s.clientSync(false))
		r.Post("/finish", s.clientSync(true))
	})

	// Portal proktor (cookie).
	csrf := http.NewCrossOriginProtection()
	r.Group(func(r chi.Router) {
		r.Use(csrf.Handler, jsonLimits)
		r.With(httprate.LimitByIP(60, time.Minute)).Get("/auth/google", s.googleStart)
		r.With(httprate.LimitByIP(60, time.Minute)).Get("/auth/google/callback", s.googleCallback)
		if cfg.DevLogin {
			r.Post("/auth/dev", s.devLogin)
		}
		r.Get("/api/config", s.publicConfig)
		r.Post("/api/logout", s.logout)
		r.Group(func(r chi.Router) {
			r.Use(s.requireProctor)
			r.Get("/api/me", s.me)
			r.Patch("/api/me", s.updateMe)
			r.Get("/api/exams", s.listExams)
			r.Post("/api/exams", s.issueToken)
			r.Get("/api/exams/{id}", s.getExam)
			r.Post("/api/exams/{id}/close", s.closeExam)
			r.Get("/api/participants/{id}/activities", s.activities)
			r.Post("/api/participants/{id}/finish", s.finishParticipant)
			// Superadmin hanya memantau, tidak mengubah ujian proktor lain.
			r.Group(func(r chi.Router) {
				r.Use(s.requireSuperadmin)
				r.Get("/api/admin/proctors", s.adminProctors)
				r.Get("/api/admin/proctors/{id}", s.adminProctor)
				r.Get("/api/admin/exams/{id}", s.adminExam)
				r.Get("/api/admin/participants/{id}/activities", s.adminActivities)
			})
		})
	})
	r.HandleFunc("/api/*", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Alamat API tidak ditemukan")
	})
	r.Get("/*", webui.Handler().ServeHTTP)
	return r
}

// ---- Middleware ----

// realIP hanya memakai entri terakhir X-Forwarded-For, yaitu yang ditulis oleh
// reverse proxy kita sendiri; entri sebelumnya bisa dipalsukan klien.
func (s *Server) realIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.TrustProxy {
			parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
			if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
				r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
			}
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func jsonLimits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

type ctxKey struct{}

func (s *Server) requireProctor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "Silakan login")
			return
		}
		p, err := s.store.ProctorBySession(r.Context(), hashToken(c.Value))
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "Sesi berakhir, silakan login lagi")
			return
		} else if err != nil {
			fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	})
}

func proctor(r *http.Request) store.Proctor { return r.Context().Value(ctxKey{}).(store.Proctor) }

// ---- Util ----

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Hanya hash yang disimpan, sehingga kebocoran database tidak membocorkan sesi.
func hashToken(t string) []byte {
	h := sha256.Sum256([]byte(t))
	return h[:]
}

// examToken membuat kode 6 karakter tanpa huruf/angka yang mirip (0/O, 1/I/L).
func examToken() string {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	out := make([]byte, 0, 6)
	b := make([]byte, 1)
	for len(out) < 6 {
		rand.Read(b)
		if int(b[0]) < 256/len(alphabet)*len(alphabet) { // hindari bias modulo
			out = append(out, alphabet[int(b[0])%len(alphabet)])
		}
	}
	return string(out)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

func badRequest(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusBadRequest, "invalid", msg)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Data tidak ditemukan")
		return
	}
	slog.Error("permintaan gagal", "path", r.URL.Path, "id", middleware.GetReqID(r.Context()), "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan di server")
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		badRequest(w, "Format data tidak valid")
		return false
	}
	return true
}

func clip(s string, n int) string {
	s = strings.ToValidUTF8(strings.ReplaceAll(strings.TrimSpace(s), "\x00", ""), "")
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
