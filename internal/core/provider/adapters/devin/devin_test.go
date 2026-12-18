package devin

import "testing"

func TestParseVersion(t *testing.T) {
	for out, want := range map[string]string{
		"devin 3000.16.16 (37875ab7ce1e)\n": "3000.16.16",
		"3000.17.0":                         "3000.17.0",
		"":                                  "",
	} {
		if got := ParseVersion(out); got != want {
			t.Errorf("ParseVersion(%q) = %q, want %q", out, got, want)
		}
	}
}

func TestParseAuthStatusLoggedIn(t *testing.T) {
	out := "Logged in (via Devin).\n\nUser:\n  Name:              Example\n  Email:             dev@example.com\n\nAccount:\n  Tier:              Devin Pro\n  Plan:              Pro\n"
	authenticated, email, plan := ParseAuthStatus(out)
	if !authenticated || email != "dev@example.com" || plan != "Pro" {
		t.Fatalf("ParseAuthStatus = %v, %q, %q", authenticated, email, plan)
	}
}

func TestParseAuthStatusNotLoggedIn(t *testing.T) {
	out := "Not logged in.\n  Credentials path: C:\\profile\\AppData\\Roaming\\devin\\credentials.toml\n"
	if authenticated, _, _ := ParseAuthStatus(out); authenticated {
		t.Fatal("\"Not logged in\" must not count as authenticated")
	}
}
