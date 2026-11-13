package main

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"strings"
)

type config struct {
	databaseURL string
	jwtSecret   string
	resendKey   string
	resendFrom  string
}

func loadConfig(requireTLS bool) (config, error) {
	var c config
	var problems []error
	required := func(name string) string {
		value := os.Getenv(name)
		if strings.TrimSpace(value) == "" {
			problems = append(problems, fmt.Errorf("%s is required", name))
			return ""
		}
		return value
	}

	c.databaseURL = required("DATABASE_URL")
	if c.databaseURL != "" {
		u, err := url.Parse(c.databaseURL)
		if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" ||
			strings.Trim(u.Path, "/") == "" || u.User == nil || u.User.Username() == "" {
			problems = append(problems, errors.New("DATABASE_URL must be a PostgreSQL connection URL with a user, host and database"))
		} else if requireTLS {
			switch u.Query().Get("sslmode") {
			case "", "require", "verify-ca", "verify-full":
			default:
				problems = append(problems, errors.New("DATABASE_URL must require TLS for the hosted account service"))
			}
		}
	}
	c.jwtSecret = required("JWT_SECRET")
	if c.jwtSecret != "" && len(c.jwtSecret) < 32 {
		problems = append(problems, errors.New("JWT_SECRET must be at least 32 bytes"))
	}
	c.resendKey = required("RESEND_API_KEY")
	c.resendFrom = required("RESEND_FROM")
	if c.resendFrom != "" {
		if _, err := mail.ParseAddress(c.resendFrom); err != nil {
			problems = append(problems, errors.New("RESEND_FROM must be one valid email address"))
		}
	}

	return c, errors.Join(problems...)
}
