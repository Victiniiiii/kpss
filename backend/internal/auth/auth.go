package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "user_id"

// Claims, Supabase Auth'ten gelen JWT'nin içindeki standart alanlar.
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// VerifySupabase, Supabase JWT'sini doğrular ve user id döner.
// Supabase token'ları HS256 (eski JWT secret) veya ES256 (yeni asimetrik
// anahtarlar) ile imzalanır. ES256 anahtarları Supabase'in JWKS endpointinden
// alınır ve cache'lenir.
func VerifySupabase(tokenString, secret, supabaseURL string) (string, error) {
	claims := &Claims{}
	unsigned, _, err := new(jwt.Parser).ParseUnverified(tokenString, claims)
	if err != nil {
		return "", err
	}
	alg := unsigned.Header["alg"]
	kid, _ := unsigned.Header["kid"].(string)

	var key any
	switch alg {
	case "HS256":
		key = []byte(secret)
	case "ES256":
		key, err = jwksKey(supabaseURL, kid)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("beklenmeyen imza algoritması")
	}

	parser := jwt.NewParser()
	token, err := parser.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		switch t.Method.Alg() {
		case "HS256", "ES256":
			return key, nil
		default:
			return nil, errors.New("beklenmeyen imza algoritması")
		}
	})
	if err != nil {
		return "", err
	}
	if !token.Valid {
		return "", errors.New("geçersiz token")
	}

	return cleanSubject(claims.Subject), nil
}

// cleanSubject, Supabase'in bazı sürümlerinde "subject=" öneki eklediği
// subject alanını temizler.
func cleanSubject(sub string) string {
	if strings.HasPrefix(sub, "subject=") {
		return strings.TrimPrefix(sub, "subject=")
	}
	return sub
}

var (
	jwksCache     = map[string]*ecdsa.PublicKey{}
	jwksCacheMu   sync.RWMutex
	jwksFetchedAt time.Time
)

type jwksDoc struct {
	Keys []struct {
		Kty string `json:"kty"`
		Crv string `json:"crv"`
		Kid string `json:"kid"`
		X   string `json:"x"`
		Y   string `json:"y"`
	} `json:"keys"`
}

// jwksKey, Supabase'in JWKS endpointinden kid eşleşen public key'i döner.
// Anahtarlar 1 saat cache'lenir; ağ hatasında cache'teki anahtarlar kullanılır.
func jwksKey(supabaseURL, kid string) (*ecdsa.PublicKey, error) {
	jwksCacheMu.RLock()
	k, ok := jwksCache[kid]
	age := time.Since(jwksFetchedAt)
	jwksCacheMu.RUnlock()
	if ok && age < time.Hour {
		return k, nil
	}

	if supabaseURL == "" {
		return nil, errors.New("Supabase URL gerekli")
	}
	resp, err := http.Get(supabaseURL + "/auth/v1/.well-known/jwks.json")
	if err != nil {
		if k != nil {
			return k, nil
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("JWKS alınamadı: " + resp.Status)
	}

	var doc jwksDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, err
	}

	jwksCacheMu.Lock()
	defer jwksCacheMu.Unlock()
	for _, key := range doc.Keys {
		if key.Kty == "EC" && key.Crv == "P-256" {
			xb, err1 := base64.RawURLEncoding.DecodeString(key.X)
			yb, err2 := base64.RawURLEncoding.DecodeString(key.Y)
			if err1 != nil || err2 != nil {
				continue
			}
			pk := &ecdsa.PublicKey{Curve: elliptic.P256(),
				X: new(big.Int).SetBytes(xb), Y: new(big.Int).SetBytes(yb)}
			if key.Kid != "" {
				jwksCache[key.Kid] = pk
			}
		}
	}
	jwksFetchedAt = time.Now()
	if pk := jwksCache[kid]; pk != nil {
		return pk, nil
	}
	return nil, errors.New("kid eşleşen anahtar bulunamadı")
}

// VerifyHS256 yalnızca HS256 (eski tarz) doğrular; uyumluluk için tutulur.
func VerifyHS256(tokenString, secret string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("beklenmeyen imza algoritması")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return "", errors.New("geçersiz token")
	}

	return cleanSubject(claims.Subject), nil
}

// WithUserID, doğrulanmış kullanıcı id'sini context'e ekler.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserID, context'ten kullanıcı id'sini okur.
func UserID(ctx context.Context) string {
	if v, ok := ctx.Value(userIDKey).(string); ok {
		return v
	}
	return ""
}
