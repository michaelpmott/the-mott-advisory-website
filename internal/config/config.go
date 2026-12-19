// Package config loads runtime settings from the environment and an optional
// .env file.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

type Config struct {
	Port string
	// ContactEmail is where scorecard notifications go and where visitors
	// replying to their results reach. It is never shown on the site.
	ContactEmail string
	// EmailFrom is the Forward Email alias that sends scorecard results, and
	// ForwardEmailToken is the account's API token.
	EmailFrom         string
	ForwardEmailToken string
	BookingURL        string
	// LinkedInURL is the profile linked from the footer. Empty hides it.
	LinkedInURL string
	// SiteURL is the public origin, without a trailing slash, used for
	// absolute URLs in sitemap.xml and robots.txt.
	SiteURL string
	// GTMID is the Google Tag Manager container ID, from GTM_ID. Empty, the
	// default, loads no analytics. It's only used in production, so local and
	// preview visits don't count.
	GTMID string
	// Env is "development" or "production". Development shows draft blog
	// posts, labeled as drafts, so they can be reviewed before publishing.
	Env string
}

// Development reports whether the site runs in development mode. Anything
// other than APP_ENV=development, including no value, is production, so a
// deploy that forgets the setting never shows drafts.
func (c Config) Development() bool { return c.Env == "development" }

// EmailEnabled reports whether everything needed to email scorecard results is
// set. Without it, the scorecard works but doesn't offer email.
func (c Config) EmailEnabled() bool {
	return c.EmailFrom != "" && c.ForwardEmailToken != "" && c.ContactEmail != ""
}

// Load reads configuration from environment variables, applying defaults.
// A .env file in the working directory, if there is one, fills in variables
// the environment doesn't already set.
func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}
	return Config{
		Port:              getenv("PORT", "8080"),
		ContactEmail:      os.Getenv("CONTACT_EMAIL"),
		EmailFrom:         unquote(os.Getenv("EMAIL_FROM")),
		ForwardEmailToken: os.Getenv("FORWARDEMAIL_API_TOKEN"),
		LinkedInURL:       os.Getenv("LINKEDIN_URL"),
		BookingURL:        getenv("BOOKING_URL", "https://cal.com/michaelmott/discovery-call"),
		SiteURL:           strings.TrimRight(getenv("SITE_URL", "https://themottadvisory.com"), "/"),
		GTMID:             os.Getenv("GTM_ID"),
		Env:               getenv("APP_ENV", "production"),
	}, nil
}

// unquote removes one pair of matching quotes around s. Hosting dashboards
// keep quotes that a .env file would drop, so a value copied from one to the
// other can arrive with them.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv sets variables from a file of KEY=VALUE lines. Blank lines and
// lines starting with # are skipped, and a value may be wrapped in single or
// double quotes. Variables already set in the environment win, so a real
// environment always overrides the file. A missing file is not an error.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return fmt.Errorf("%s line %d: want KEY=VALUE", path, n)
		}
		val = strings.TrimSpace(val)
		val = unquote(val)
		if _, set := os.LookupEnv(key); !set {
			os.Setenv(key, val)
		}
	}
	return sc.Err()
}
