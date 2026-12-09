package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

const authCookieName = "wacalls_auth"

func authTokenFromEnv() string {
	return strings.TrimSpace(os.Getenv("WACALLS_AUTH_TOKEN"))
}

func (s *server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if s.authToken == "" {
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": false, "authenticated": true})
		return
	}
	cookie, err := r.Cookie(authCookieName)
	authed := err == nil && subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.authToken)) == 1
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": true, "authenticated": authed})
}

func (s *server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if s.authToken == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "WACALLS_AUTH_TOKEN is not configured"})
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || subtle.ConstantTimeCompare([]byte(body.Token), []byte(s.authToken)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid access token"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: authCookieName, Value: s.authToken, Path: "/", HttpOnly: true,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: 30 * 24 * 60 * 60,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func (s *server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: authCookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: -1, Expires: time.Unix(1, 0),
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

func (s *server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.authToken == "" || !strings.HasPrefix(r.URL.Path, "/api/") ||
			r.URL.Path == "/api/auth/status" || r.URL.Path == "/api/auth/login" {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(authCookieName)
		if err != nil || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.authToken)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
