package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

type webhookConfigRequest struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
	Secret  string `json:"secret"`
}

func (s *server) handleWebhookConfigGet(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.sessions.store.getWebhookConfig(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read webhook configuration"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": cfg.Enabled,
		"url": cfg.URL,
		"secretConfigured": cfg.Secret != "",
	})
}

func (s *server) handleWebhookConfigPut(w http.ResponseWriter, r *http.Request) {
	var body webhookConfigRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	body.URL = strings.TrimSpace(body.URL)
	body.Secret = strings.TrimSpace(body.Secret)
	if body.Enabled {
		u, err := url.ParseRequestURI(body.URL)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url must be a valid http or https URL"})
			return
		}
		if body.Secret == "" {
			// Preserve an already configured secret when only changing URL/enabled.
			current, getErr := s.sessions.store.getWebhookConfig(r.Context())
			if getErr != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read current webhook configuration"})
				return
			}
			body.Secret = current.Secret
			if body.Secret == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "secret is required when enabling the webhook"})
				return
			}
		}
	}

	cfg := webhookConfig{Enabled: body.Enabled, URL: body.URL, Secret: body.Secret}
	if !cfg.Enabled {
		// Keep URL and secret so the integration can be re-enabled without re-entering credentials.
		current, err := s.sessions.store.getWebhookConfig(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read current webhook configuration"})
			return
		}
		if cfg.URL == "" {
			cfg.URL = current.URL
		}
		if cfg.Secret == "" {
			cfg.Secret = current.Secret
		}
	}
	if err := s.sessions.store.saveWebhookConfig(r.Context(), cfg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save webhook configuration"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": cfg.Enabled,
		"url": cfg.URL,
		"secretConfigured": cfg.Secret != "",
	})
}

func (s *server) handleWebhookConfigDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.sessions.store.saveWebhookConfig(r.Context(), webhookConfig{}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not remove webhook configuration"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
