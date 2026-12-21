package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

const oauthCookie = "exambro_oauth"

func (s *Server) oauth() *oauth2.Config {
	return &oauth2.Config{
		ClientID: s.cfg.GoogleClientID, ClientSecret: s.cfg.GoogleClientSecret,
		Endpoint: endpoints.Google, RedirectURL: s.cfg.BaseURL + "/auth/google/callback",
		Scopes: []string{"openid", "email", "profile"},
	}
}

func (s *Server) cookie(name, value string, maxAge time.Duration) *http.Cookie {
	c := &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true,
		Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds())}
	if value == "" {
		c.MaxAge = -1
	}
	return c
}

func (s *Server) googleStart(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.GoogleEnabled() {
		http.Redirect(w, r, "/login?error=google_off", http.StatusFound)
		return
	}
	state, verifier := randomToken(), oauth2.GenerateVerifier()
	http.SetCookie(w, s.cookie(oauthCookie, state+"."+verifier, 10*time.Minute))
	http.Redirect(w, r, s.oauth().AuthCodeURL(state, oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "select_account")), http.StatusFound)
}

func (s *Server) googleCallback(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, s.cookie(oauthCookie, "", 0))
	c, err := r.Cookie(oauthCookie)
	if err != nil {
		http.Redirect(w, r, "/login?error=state", http.StatusFound)
		return
	}
	state, verifier, _ := strings.Cut(c.Value, ".")
	if state == "" || r.URL.Query().Get("state") != state {
		http.Redirect(w, r, "/login?error=state", http.StatusFound)
		return
	}
	email, name, avatar, err := s.googleUser(r, verifier)
	if err != nil {
		http.Redirect(w, r, "/login?error=google", http.StatusFound)
		return
	}
	if err := s.login(w, r, email, name, avatar); err != nil {
		fail(w, r, err)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusFound)
}

func (s *Server) googleUser(r *http.Request, verifier string) (email, name, avatar string, err error) {
	cfg := s.oauth()
	tok, err := cfg.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return
	}
	res, err := cfg.Client(r.Context(), tok).Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		return
	}
	defer res.Body.Close()
	var u struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if res.StatusCode != http.StatusOK {
		err = errors.New("userinfo Google: " + res.Status)
	} else if err = json.NewDecoder(res.Body).Decode(&u); err == nil && (u.Email == "" || !u.EmailVerified) {
		err = errors.New("email Google belum terverifikasi")
	}
	return u.Email, u.Name, u.Picture, err
}

func (s *Server) devLogin(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email string }
	if !decode(w, r, &in) {
		return
	}
	a, err := mail.ParseAddress(in.Email)
	if err != nil {
		badRequest(w, "Email tidak valid")
		return
	}
	name, _, _ := strings.Cut(a.Address, "@")
	if err := s.login(w, r, a.Address, name, ""); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request, email, name, avatar string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if name = clip(name, 120); name == "" {
		name = email
	}
	p, err := s.store.UpsertProctor(r.Context(), email, name, avatar)
	if err != nil {
		return err
	}
	token := randomToken()
	if err := s.store.CreateWebSession(r.Context(), hashToken(token), p.ID, time.Now().Add(sessionTTL)); err != nil {
		return err
	}
	http.SetCookie(w, s.cookie(cookieName, token, sessionTTL))
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.store.DeleteWebSession(r.Context(), hashToken(c.Value)); err != nil {
			fail(w, r, err)
			return
		}
	}
	http.SetCookie(w, s.cookie(cookieName, "", 0))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) publicConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"google": s.cfg.GoogleEnabled(), "dev_login": s.cfg.DevLogin})
}
