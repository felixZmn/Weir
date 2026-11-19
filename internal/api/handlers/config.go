package handlers

import "net/http"

// Config serves public sign-in settings. It does not return discovery or rewrite URLs.
type Config struct {
	Issuer   string
	Audience string
	ClientID string
}

func (h *Config) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	clientID := h.ClientID
	if clientID == "" {
		clientID = h.Audience
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"issuer":   h.Issuer,
		"clientId": clientID,
		"audience": h.Audience,
	})
}
