//go:build integration

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginLimitsSecondFactorGuesses(t *testing.T) {
	a, user := invitationSecurityFixture(t)
	ctx := context.Background()
	secret := "JBSWY3DPEHPK3PXP"
	sealed, err := sealSecret(a.Config.TOTPKey, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.DB.Exec(ctx, `INSERT INTO user_totp(user_id,secret,enabled) VALUES($1,$2,true)`, user.ID, sealed); err != nil {
		t.Fatal(err)
	}
	login := func(code string) int {
		body, _ := json.Marshal(map[string]string{"email": user.Email, "password": invitationTestPassword, "totp_code": code})
		r := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(body))
		r.Header.Set("Origin", a.Config.AppURL)
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		return w.Code
	}
	// Asking which factor is needed (no code) is not a guess and is never counted.
	for i := 0; i < 3; i++ {
		if got := login(""); got != 401 {
			t.Fatalf("login without code: %d, want 401", got)
		}
	}
	wrong := "000000"
	if totpAt(secret, time.Now().Unix()/30) == wrong {
		wrong = "000001"
	}
	for i := 0; i < 10; i++ {
		if got := login(wrong); got != 401 {
			t.Fatalf("guess %d: %d, want 401", i+1, got)
		}
	}
	// Past the limit even the correct code is refused until the window ends.
	if got := login(totpAt(secret, time.Now().Unix()/30)); got != 429 {
		t.Fatalf("correct code after 10 guesses: %d, want 429", got)
	}
}

// An invited account has no Argon2 hash yet; it must fail like an unknown one.
func TestLoginPendingAccountIsNotDistinguishable(t *testing.T) {
	a, _ := invitationSecurityFixture(t)
	if _, err := a.DB.Exec(context.Background(), `INSERT INTO users(name,email,password_hash,active) VALUES('Pending','pending@example.test','setup-required$x',false)`); err != nil {
		t.Fatal(err)
	}
	for _, email := range []string{"pending@example.test", "unknown@example.test"} {
		body, _ := json.Marshal(map[string]string{"email": email, "password": invitationTestPassword})
		r := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(body))
		r.Header.Set("Origin", a.Config.AppURL)
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatalf("%s: %d, want 401", email, w.Code)
		}
	}
}
