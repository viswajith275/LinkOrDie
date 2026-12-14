package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const csrfCookie = "csrf_token"

func CSRF(secret string, secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie(csrfCookie)
		if err != nil || !validCSRFToken(secret, cookie) {
			cookie = newCSRFToken(secret)
			http.SetCookie(c.Writer, &http.Cookie{
				Name: csrfCookie, Value: cookie, Path: "/", Secure: secure,
				SameSite: http.SameSiteLaxMode, MaxAge: 86400,
			})
		}

		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			token := c.GetHeader("X-CSRF-Token")
			if token == "" {
				_ = c.Request.ParseForm()
				token = c.Request.Form.Get("_csrf")
			}
			if !validCSRFToken(secret, cookie) || subtle.ConstantTimeCompare([]byte(cookie), []byte(token)) != 1 {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
		}
		c.Next()
	}
}

func newCSRFToken(secret string) string {
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		panic(err)
	}
	value := base64.RawURLEncoding.EncodeToString(nonce)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(value))
	return value + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func validCSRFToken(secret, token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(parts[0]))
	return hmac.Equal(signature, mac.Sum(nil))
}
