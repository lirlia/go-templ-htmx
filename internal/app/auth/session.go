package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

const cookieName = "admin_session"

type Claims struct {
	Sub string    `json:"sub"`
	Exp time.Time `json:"exp"`
}

func SetSession(w http.ResponseWriter, secret []byte, sub string, ttl time.Duration) error {
	c := Claims{
		Sub: sub,
		Exp: time.Now().UTC().Add(ttl),
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	sig := sign(secret, raw)
	val := base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig)

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    val,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
	return nil
}

func ClearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

func RequireSession(secret []byte, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := GetSession(r, secret)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func GetSession(r *http.Request, secret []byte) (Claims, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return Claims{}, false
	}
	claims, err := parse(secret, c.Value)
	if err != nil {
		return Claims{}, false
	}
	if time.Now().UTC().After(claims.Exp) {
		return Claims{}, false
	}
	return claims, true
}

func parse(secret []byte, v string) (Claims, error) {
	parts := strings.Split(v, ".")
	if len(parts) != 2 {
		return Claims{}, errors.New("bad token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, err
	}
	want := sign(secret, raw)
	if !hmac.Equal(sig, want) {
		return Claims{}, errors.New("bad signature")
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return Claims{}, err
	}
	return c, nil
}

func sign(secret, msg []byte) []byte {
	m := hmac.New(sha256.New, secret)
	_, _ = m.Write(msg)
	return m.Sum(nil)
}

