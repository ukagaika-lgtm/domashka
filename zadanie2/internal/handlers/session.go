package handlers

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	sessions      = make(map[string]int64)
	sessionMux    sync.RWMutex
	sessionSecret []byte
)

// SetSessionSecret задаёт секрет для подписи cookie.
func SetSessionSecret(secret string) {
	sessionSecret = []byte(secret)
}

func signSession(sessionID string) string {
	mac := hmac.New(sha256.New, sessionSecret)
	mac.Write([]byte(sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

func createSession(userID int64) (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	sessionID := hex.EncodeToString(bytes)

	sessionMux.Lock()
	sessions[sessionID] = userID
	sessionMux.Unlock()

	return sessionID, nil
}

func getUserID(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, false
	}

	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return 0, false
	}

	sessionID := parts[0]
	signature := parts[1]

	if !hmac.Equal([]byte(signature), []byte(signSession(sessionID))) {
		return 0, false
	}

	sessionMux.RLock()
	userID, ok := sessions[sessionID]
	sessionMux.RUnlock()

	return userID, ok
}

func deleteSession(sessionToken string) {
	parts := strings.Split(sessionToken, ".")
	sessionID := parts[0]

	sessionMux.Lock()
	delete(sessions, sessionID)
	sessionMux.Unlock()
}

func setSessionCookie(w http.ResponseWriter, sessionID string) {
	token := sessionID + "." + signSession(sessionID)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})
}
