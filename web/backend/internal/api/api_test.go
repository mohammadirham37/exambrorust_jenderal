package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"exambro/internal/config"
	"exambro/internal/store"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	bearer string
}

func (c *client) do(method, path string, body any, want int) map[string]any {
	c.t.Helper()
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	if c.bearer != "" {
		r.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if w.Code != want {
		c.t.Fatalf("%s %s: status %d, ingin %d: %s", method, path, w.Code, want, w.Body)
	}
	for _, k := range w.Result().Cookies() {
		if k.Name == cookieName {
			c.cookie = k
		}
	}
	out := map[string]any{}
	json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

func setup(t *testing.T) (http.Handler, *store.Store) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	st, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.DB.Close)
	if _, err := st.DB.Exec(context.Background(), `TRUNCATE proctors CASCADE`); err != nil {
		t.Fatal(err)
	}
	return New(config.Config{BaseURL: "http://localhost", DevLogin: true,
		SuperadminEmails: []string{"admin@pusat.id"}}, st), st
}

func loginProctor(t *testing.T, h http.Handler, email string) *client {
	c := &client{t: t, h: h}
	c.do("POST", "/auth/dev", map[string]string{"email": email}, 204)
	return c
}

func joinBody(token, name string) map[string]string {
	return map[string]string{"proctor_email": "Guru@Sekolah.id", "token": token, "name": name, "device_id": "dev-1", "platform": "android"}
}

func TestExamFlow(t *testing.T) {
	h, st := setup(t)
	p := loginProctor(t, h, "guru@sekolah.id")
	form := map[string]any{"url": "https://forms.gle/abc", "extra_hosts": []string{"https://sso.kampus.ac.id/x"}}
	p.do("POST", "/api/exams", form, 400) // ruangan belum diisi
	p.do("PATCH", "/api/me", map[string]string{"room_name": "SMA 1"}, 200)
	exam := p.do("POST", "/api/exams", form, 200)
	id, token := exam["id"].(string), exam["token"].(string)

	siswa := &client{t: t, h: h}
	siswa.do("POST", "/api/client/login", joinBody("SALAH1", "Budi"), 401)
	res := siswa.do("POST", "/api/client/login", joinBody(token, "Budi"), 200)
	siswa.bearer = res["session_token"].(string)
	hosts := res["allowed_hosts"].([]any)
	for _, want := range []string{"forms.gle", "docs.google.com", "sso.kampus.ac.id"} {
		if !slices.Contains(hosts, any(want)) {
			t.Errorf("%s tidak ada di allowed_hosts %v", want, hosts)
		}
	}

	// Pengiriman ulang aktivitas yang sama tidak boleh dihitung dua kali.
	events := map[string]any{"locked": true, "events": []map[string]any{
		{"id": "0b8b6d5e-0000-4000-8000-000000000001", "type": "app_left", "age_ms": 1000},
		{"id": "0b8b6d5e-0000-4000-8000-000000000002", "type": "navigation_blocked", "detail": "google.com"},
	}}
	siswa.do("POST", "/api/client/sync", events, 200)
	if n := siswa.do("POST", "/api/client/sync", events, 200)["violation_count"]; n != 1.0 {
		t.Errorf("violation_count = %v, ingin 1", n)
	}

	// Generate ulang: token lama mati, siswa yang sudah masuk tidak terpengaruh.
	second := p.do("POST", "/api/exams", form, 200)
	if second["id"] != id || second["token"] == token {
		t.Errorf("generate ulang harus memakai ujian yang sama dengan token baru")
	}
	siswa.do("POST", "/api/client/login", joinBody(token, "Ani"), 401)
	siswa.do("POST", "/api/client/sync", map[string]any{"locked": true}, 200)

	// Token kedaluwarsa.
	st.DB.Exec(context.Background(), `UPDATE exams SET token_expires_at = now() - interval '1 second'`)
	e := siswa.do("POST", "/api/client/login", joinBody(second["token"].(string), "Ani"), 401)
	if e["error"].(map[string]any)["code"] != "token_expired" {
		t.Errorf("kode error = %v", e)
	}

	// Masuk ulang di perangkat yang sama melanjutkan baris lama dan tercatat.
	token = p.do("POST", "/api/exams", form, 200)["token"].(string)
	old := *siswa
	res = siswa.do("POST", "/api/client/login", joinBody(token, "budi"), 200)
	siswa.bearer = res["session_token"].(string)
	if res["violation_count"] != 2.0 {
		t.Errorf("masuk ulang harus menambah pelanggaran: %v", res["violation_count"])
	}
	old.do("POST", "/api/client/sync", map[string]any{}, 401)

	siswa.do("POST", "/api/client/finish", map[string]any{}, 200)
	detail := p.do("GET", "/api/exams/"+id, nil, 200)
	people := detail["participants"].([]any)
	if len(people) != 1 || people[0].(map[string]any)["finished_at"] == nil {
		t.Errorf("peserta = %v", people)
	}
}

func TestSameNameOnAnotherDevice(t *testing.T) {
	h, _ := setup(t)
	p := loginProctor(t, h, "guru@sekolah.id")
	p.do("PATCH", "/api/me", map[string]string{"room_name": "SMA 1"}, 200)
	exam := p.do("POST", "/api/exams", map[string]any{"url": "https://ujian.id"}, 200)
	join := func(name, device string) any {
		body := joinBody(exam["token"].(string), name)
		body["device_id"] = device
		return (&client{t: t, h: h}).do("POST", "/api/client/login", body, 200)["violation_count"]
	}
	for _, c := range []struct {
		name, device string
		want         float64
	}{{"Budi", "a", 0}, {"Ani", "a", 0}, {"budi", "b", 1}} {
		if n := join(c.name, c.device); n != c.want {
			t.Errorf("%s di %s = %v, ingin %v", c.name, c.device, n, c.want)
		}
	}
}

func TestCloseExamFinishesStudents(t *testing.T) {
	h, _ := setup(t)
	p := loginProctor(t, h, "guru@sekolah.id")
	p.do("PATCH", "/api/me", map[string]string{"room_name": "SMA 1"}, 200)
	exam := p.do("POST", "/api/exams", map[string]any{"url": "https://ujian.id"}, 200)
	siswa := &client{t: t, h: h}
	siswa.bearer = siswa.do("POST", "/api/client/login", joinBody(exam["token"].(string), "Budi"), 200)["session_token"].(string)
	p.do("POST", "/api/exams/"+exam["id"].(string)+"/close", nil, 204)
	if r := siswa.do("POST", "/api/client/sync", map[string]any{"locked": true}, 200); r["finished"] != true {
		t.Errorf("ujian ditutup harus melepas siswa: %v", r)
	}
}

func TestProctorsAreIsolated(t *testing.T) {
	h, _ := setup(t)
	a, b := loginProctor(t, h, "guru@sekolah.id"), loginProctor(t, h, "lain@sekolah.id")
	a.do("PATCH", "/api/me", map[string]string{"room_name": "A"}, 200)
	exam := a.do("POST", "/api/exams", map[string]any{"url": "https://ujian.id"}, 200)
	id := exam["id"].(string)
	siswa := &client{t: t, h: h}
	siswa.do("POST", "/api/client/login", joinBody(exam["token"].(string), "Budi"), 200)
	person := a.do("GET", "/api/exams/"+id, nil, 200)["participants"].([]any)[0].(map[string]any)["id"].(string)

	b.do("GET", "/api/exams/"+id, nil, 404)
	b.do("POST", "/api/exams/"+id+"/close", nil, 404)
	b.do("POST", "/api/participants/"+person+"/finish", nil, 404)
	(&client{t: t, h: h}).do("GET", "/api/exams", nil, 401)
}

func TestSuperadminMonitorsEveryone(t *testing.T) {
	h, _ := setup(t)
	guru, admin := loginProctor(t, h, "guru@sekolah.id"), loginProctor(t, h, "Admin@Pusat.id")
	guru.do("PATCH", "/api/me", map[string]string{"room_name": "A"}, 200)
	exam := guru.do("POST", "/api/exams", map[string]any{"url": "https://ujian.id"}, 200)["id"].(string)
	token := guru.do("GET", "/api/exams/"+exam, nil, 200)["exam"].(map[string]any)["token"].(string)
	(&client{t: t, h: h}).do("POST", "/api/client/login", joinBody(token, "Budi"), 200)

	if admin.do("GET", "/api/me", nil, 200)["is_superadmin"] != true || guru.do("GET", "/api/me", nil, 200)["is_superadmin"] != false {
		t.Error("is_superadmin salah")
	}
	list, err := http.NewRequest("GET", "/api/admin/proctors", nil)
	if err != nil {
		t.Fatal(err)
	}
	list.AddCookie(admin.cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, list)
	var rows []store.ProctorSummary
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil || len(rows) != 2 {
		t.Fatalf("daftar proktor: %v %s", err, w.Body)
	}
	i := slices.IndexFunc(rows, func(p store.ProctorSummary) bool { return p.Email == "guru@sekolah.id" })
	if p := rows[i]; p.ExamCount != 1 || !p.ExamOpen || p.StudentCount != 1 || p.OnlineCount != 1 {
		t.Errorf("ringkasan guru = %+v", p)
	}
	if p := rows[1-i]; p.ExamCount != 0 || p.ExamOpen || p.StudentCount != 0 {
		t.Errorf("ringkasan admin = %+v", p)
	}

	paths := []string{"/api/admin/proctors/" + rows[i].ID, "/api/admin/exams/" + exam}
	people := admin.do("GET", paths[1], nil, 200)["participants"].([]any)
	paths = append(paths, "/api/admin/participants/"+people[0].(map[string]any)["id"].(string)+"/activities", "/api/admin/proctors")
	for _, p := range paths {
		admin.do("GET", p, nil, 200)
		guru.do("GET", p, nil, 403)
		(&client{t: t, h: h}).do("GET", p, nil, 401)
	}
	admin.do("POST", "/api/exams/"+exam+"/close", nil, 404) // hanya memantau
}

func TestExamURLValidation(t *testing.T) {
	for _, bad := range []string{"", "forms.gle/x", "javascript:alert(1)", "file:///etc/passwd", "https://", "https://a:b@x.id"} {
		if _, err := parseExamURL(bad); err == nil {
			t.Errorf("%q seharusnya ditolak", bad)
		}
	}
}
