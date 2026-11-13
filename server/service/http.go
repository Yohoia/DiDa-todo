package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/Yohoia/DiDa-todo/server/database"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const issuer = "dida"

type dataStore interface {
	Ping(context.Context) error
	User(context.Context, int64) (database.User, error)
	AllowSend(context.Context, string) error
	IssueCode(context.Context, string, []byte) error
	CancelCode(context.Context, string, []byte) error
	VerifyCode(context.Context, string, []byte) (database.User, error)
}

type mailer func(context.Context, string, string) error

type Service struct {
	db     dataStore
	secret []byte
	mail   mailer

	now func() time.Time
}

func Handler(db *database.Store, secret string, send func(context.Context, string, string) error) http.Handler {
	return (&Service{db: db, secret: []byte(secret), mail: send, now: time.Now}).routes()
}

func (s *Service) routes() *gin.Engine {
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Recovery(), gin.LoggerWithConfig(gin.LoggerConfig{
		SkipQueryString: true,
		Formatter: func(p gin.LogFormatterParams) string {
			return fmt.Sprintf("%s %s %d %s\n", p.Method, p.Path, p.StatusCode, p.Latency)
		},
	}), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
		if c.GetHeader("Origin") != "" {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	})
	r.GET("/health", func(c *gin.Context) {
		if err := s.db.Ping(c.Request.Context()); err != nil {
			fail(c, 503, "unavailable")
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.POST("/api/auth/send-code", s.sendCode)
	r.POST("/api/auth/verify-code", s.verifyCode)

	api := r.Group("/api", s.authenticate)
	api.POST("/auth/logout", func(c *gin.Context) { c.Status(204) })
	api.GET("/license/check", s.checkLicense)

	return r
}

func fail(c *gin.Context, status int, code string) {
	c.AbortWithStatusJSON(status, gin.H{"error": code})
}

func internal(c *gin.Context, op string, err error) {
	log.Printf("%s failed (%T)", op, err)
	fail(c, 503, "unavailable")
}

func emailAddress(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	a, err := mail.ParseAddress(email)
	return email, err == nil && a.Address == email && len(email) <= 254 && a.Name == ""
}

func (s *Service) mac(parts ...string) []byte {
	h := hmac.New(sha256.New, s.secret)
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return h.Sum(nil)
}

func (s *Service) sendCode(c *gin.Context) {
	var input struct {
		Email string `json:"email"`
	}
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 400, "invalid_email")
		return
	}
	email, ok := emailAddress(input.Email)
	if !ok {
		fail(c, 400, "invalid_email")
		return
	}
	ctx := c.Request.Context()
	ip := c.ClientIP()
	// Vercel sets this header at its edge; local deployments use the
	// transport peer instead of trusting arbitrary forwarded headers.
	if platformIP := vercelIP(c); platformIP != "" {
		ip = platformIP
	}
	if err := s.db.AllowSend(ctx, hex.EncodeToString(s.mac("ip", ip))); err != nil {
		if errors.Is(err, database.ErrLimited) {
			fail(c, 429, "try_later")
		} else {
			internal(c, "limit send", err)
		}
		return
	}
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		internal(c, "generate code", err)
		return
	}
	code := fmt.Sprintf("%06d", value.Int64())
	mac := s.mac("code", email, code)
	if err := s.db.IssueCode(ctx, email, mac); err != nil {
		if errors.Is(err, database.ErrLimited) {
			fail(c, 429, "try_later")
		} else {
			internal(c, "issue code", err)
		}
		return
	}
	mailCtx, cancelMail := context.WithTimeout(ctx, 4*time.Second)
	err = s.mail(mailCtx, email, code)
	cancelMail()
	if err != nil {
		_ = s.db.CancelCode(ctx, email, mac)
		log.Printf("send code failed (%T)", err)
		fail(c, 503, "email_unavailable")
		return
	}
	c.JSON(200, gin.H{"success": true, "expires_in": 300})
}

func (s *Service) verifyCode(c *gin.Context) {
	var input struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 401, "invalid_code")
		return
	}
	email, ok := emailAddress(input.Email)
	if !ok || len(input.Code) != 6 || strings.Trim(input.Code, "0123456789") != "" {
		fail(c, 401, "invalid_code")
		return
	}
	u, err := s.db.VerifyCode(c.Request.Context(), email, s.mac("code", email, input.Code))
	if errors.Is(err, database.ErrCode) {
		fail(c, 401, "invalid_code")
		return
	}
	if err != nil {
		internal(c, "verify code", err)
		return
	}
	now := s.now()
	claims := claims{Email: u.Email, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: issuer, Subject: strconv.FormatInt(u.ID, 10), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(30 * 24 * time.Hour)),
	}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		internal(c, "sign token", err)
		return
	}
	c.JSON(200, gin.H{"token": token, "user": licenseAt(u, now)})
}

type claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (s *Service) authenticate(c *gin.Context) {
	prefix, raw, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if !ok || !strings.EqualFold(prefix, "Bearer") || raw == "" {
		fail(c, 401, "unauthorized")
		return
	}
	value := new(claims)
	token, err := jwt.ParseWithClaims(raw, value, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer), jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.now))
	id, idErr := strconv.ParseInt(value.Subject, 10, 64)
	if err != nil || !token.Valid || idErr != nil || id <= 0 || value.Email == "" {
		fail(c, 401, "unauthorized")
		return
	}
	c.Set("user_id", id)
	c.Set("email", value.Email)
	c.Next()
}

func licenseAt(u database.User, now time.Time) gin.H {
	end := u.TrialStarted.Add(7 * 24 * time.Hour)
	left := 0
	trial := now.Before(end)
	if trial {
		left = min(7, int((end.Sub(now)+24*time.Hour-1)/(24*time.Hour)))
	}
	return gin.H{"email": u.Email, "is_valid": true, "is_trialing": trial,
		"trial_end_at": end.UTC(), "days_left": left,
		"server_time": now.UTC()}
}

func userID(c *gin.Context) int64 { return c.MustGet("user_id").(int64) }

func (s *Service) checkLicense(c *gin.Context) {
	u, err := s.db.User(c.Request.Context(), userID(c))
	if errors.Is(err, sql.ErrNoRows) {
		fail(c, 401, "unauthorized")
		return
	}
	if err != nil {
		internal(c, "read license", err)
		return
	}
	c.JSON(200, licenseAt(u, s.now()))
}
