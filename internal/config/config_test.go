package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	src := "# comment\n\nAPP_ENV=development\nexport BOOKING_URL=\"https://cal.example/book\"\nCONTACT_EMAIL='me@example.com'\nPORT=9000\n"
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PORT", "7000") // the real environment wins over the file
	for _, k := range []string{"APP_ENV", "BOOKING_URL", "CONTACT_EMAIL"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}

	if err := loadDotEnv(path); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"APP_ENV":       "development",
		"BOOKING_URL":   "https://cal.example/book",
		"CONTACT_EMAIL": "me@example.com",
		"PORT":          "7000",
	}
	for k, v := range want {
		if got := os.Getenv(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	if err := loadDotEnv(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Errorf("missing file should be ignored, got %v", err)
	}
}

func TestLoadDotEnvBadLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("APP_ENV development\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadDotEnv(path); err == nil {
		t.Error("want an error for a line without =")
	}
}

func TestDevelopment(t *testing.T) {
	for env, want := range map[string]bool{"development": true, "production": false, "": false, "dev": false} {
		if got := (Config{Env: env}).Development(); got != want {
			t.Errorf("Env %q: Development() = %v, want %v", env, got, want)
		}
	}
}

func TestNoAnalyticsByDefault(t *testing.T) {
	t.Chdir(t.TempDir()) // no .env here
	t.Setenv("GTM_ID", "")
	os.Unsetenv("GTM_ID")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GTMID != "" {
		t.Errorf("GTMID = %q, want empty when GTM_ID is unset", cfg.GTMID)
	}
}

func TestEmailFromQuotes(t *testing.T) {
	const want = "Me <hi@example.com>"
	for _, v := range []string{want, `"` + want + `"`, `'` + want + `'`} {
		t.Setenv("EMAIL_FROM", v)
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.EmailFrom != want {
			t.Errorf("%s: got %s", v, cfg.EmailFrom)
		}
	}
}
