package user

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("rahasia-123")
	if err != nil {
		t.Fatal(err)
	}
	if h == "rahasia-123" {
		t.Fatal("password stored in plain text")
	}
	if !VerifyPassword("rahasia-123", h) {
		t.Error("correct password rejected")
	}
	if VerifyPassword("salah-123", h) {
		t.Error("wrong password accepted")
	}
}

func TestHashIsSalted(t *testing.T) {
	a, _ := HashPassword("sama-sama-123")
	b, _ := HashPassword("sama-sama-123")
	if a == b {
		t.Error("hashes must differ because of random salt")
	}
}

func TestVerifyRejectsGarbage(t *testing.T) {
	for _, h := range []string{"", "plain", "$argon2id$v=19$bad$x$y", "$bcrypt$a$b$c$d"} {
		if VerifyPassword("x", h) {
			t.Errorf("accepted malformed hash %q", h)
		}
	}
}

func TestValidRole(t *testing.T) {
	if !ValidRole("admin") || !ValidRole("staff") || !ValidRole("customer") || ValidRole("root") {
		t.Error("role validation wrong")
	}
}
