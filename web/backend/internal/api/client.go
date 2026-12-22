package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"exambro/internal/store"
)

// violationTypes adalah aktivitas yang menaikkan badge merah di dashboard.
// Jenis lain tetap dicatat sebagai informasi.
var violationTypes = map[string]bool{
	"app_left":         true, // berpindah atau keluar dari aplikasi
	"screen_unpinned":  true, // Android: sematan layar dilepas
	"split_screen":     true, // Android: layar dibagi
	"floating_window":  true, // Android: jendela melayang atau gambar-dalam-gambar
	"overlay_window":   true, // desktop: jendela lain tampil di atas soal
	"remote_session":   true, // desktop: dikendalikan lewat Remote Desktop
	"blocked_app":      true, // desktop: aplikasi terlarang ditutup paksa
	"blocked_shortcut": true, // desktop: pintasan terlarang ditekan
	"virtual_machine":  true, // berjalan di mesin virtual atau emulator
}

var platforms = []string{"windows", "macos", "linux", "android"}

func (s *Server) clientLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ProctorEmail string `json:"proctor_email"`
		Token        string `json:"token"`
		Name         string `json:"name"`
		DeviceID     string `json:"device_id"`
		DeviceName   string `json:"device_name"`
		Platform     string `json:"platform"`
		AppVersion   string `json:"app_version"`
	}
	if !decode(w, r, &in) {
		return
	}
	session := randomToken()
	j := store.JoinInput{
		ProctorEmail: strings.ToLower(clip(in.ProctorEmail, 254)), Token: strings.ToUpper(clip(in.Token, 12)),
		Name: clip(in.Name, 100), DeviceID: clip(in.DeviceID, 100), DeviceName: clip(in.DeviceName, 100),
		Platform: in.Platform, AppVersion: clip(in.AppVersion, 20), SessionHash: hashToken(session),
	}
	if j.ProctorEmail == "" || j.Token == "" || j.Name == "" {
		badRequest(w, "Email proktor, token, dan nama peserta wajib diisi")
		return
	}
	if j.DeviceID == "" || !slices.Contains(platforms, j.Platform) {
		badRequest(w, "Data perangkat tidak valid")
		return
	}
	res, err := s.store.Join(r.Context(), j)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnauthorized, "invalid_token", "Email proktor atau token salah")
		return
	case errors.Is(err, store.ErrTokenExpired):
		writeError(w, http.StatusUnauthorized, "token_expired", "Token kedaluwarsa. Minta token baru ke proktor")
		return
	case err != nil:
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"session_token": session, "exam_url": res.ExamURL,
		"allowed_hosts": allowedHosts(res.ExamURL, res.ExtraHosts),
		"room_name":     res.RoomName, "proctor_name": res.ProctorName, "participant_name": j.Name,
		"violation_count": res.ViolationCount, "sync_interval_seconds": int(syncInterval.Seconds()),
	})
}

// clientSync adalah laporan berkala. Aktivitas dikirim beserta umurnya (age_ms),
// bukan jam perangkat, karena jam perangkat siswa sering salah.
func (s *Server) clientSync(finish bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, http.StatusUnauthorized, "session_invalid", "Sesi ujian tidak valid")
			return
		}
		var in struct {
			Locked bool `json:"locked"`
			Events []struct {
				ID     string `json:"id"`
				Type   string `json:"type"`
				Detail string `json:"detail"`
				AgeMs  int64  `json:"age_ms"`
			} `json:"events"`
		}
		if !decode(w, r, &in) {
			return
		}
		if len(in.Events) > 100 {
			badRequest(w, "Terlalu banyak aktivitas dalam satu laporan")
			return
		}
		now := time.Now()
		events := make([]store.Event, 0, len(in.Events)+1)
		for _, e := range in.Events {
			if !uuidRe.MatchString(e.ID) || e.Type == "" {
				badRequest(w, "Aktivitas tidak valid")
				return
			}
			age := time.Duration(min(max(e.AgeMs, 0), int64(24*time.Hour/time.Millisecond))) * time.Millisecond
			events = append(events, store.Event{ClientID: e.ID, Type: clip(e.Type, 40), Detail: clip(e.Detail, 300),
				IsViolation: violationTypes[e.Type], OccurredAt: now.Add(-age)})
		}
		res, err := s.store.Sync(r.Context(), hashToken(token), in.Locked, finish, events)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "session_invalid", "Sesi ujian tidak valid")
			return
		} else if err != nil {
			fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"finished": res.Finished, "room_name": res.RoomName, "violation_count": res.ViolationCount,
		})
	}
}
