package configuration

import (
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Environment struct {
	DatabaseURL        string
	RedisURL           string
	ClientOrigin       string
	ServerOrigin       string
	AccessTokenSecret  string
	EncryptionKey      []byte
	GoogleClientID     string
	GoogleClientSecret string
	MailHost           string
	MailPort           int
	AppMail            string
	AppPassword        string
	ResendAPIKey       string
	MailFrom           string
	Port               string
	TrustedProxies     []string
}

func Load() (Environment, error) {
	if err := godotenv.Load(".env.development"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Environment{}, fmt.Errorf("read .env: %w", err)
	}

	var missing []string
	required := func(name string) string {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, name)
		}
		return value
	}

	neededInRelease := required
	if gin.IsDebugging() {
		neededInRelease = os.Getenv
	}

	encryptionKey, mailPort := required("ENCRYPTION_KEY"), ""
	env := Environment{
		DatabaseURL:        required("DATABASE_URL"),
		RedisURL:           required("REDIS_URL"),
		ClientOrigin:       required("CLIENT_ORIGIN"),
		ServerOrigin:       required("SERVER_ORIGIN"),
		AccessTokenSecret:  required("ACCESS_TOKEN_SECRET"),
		GoogleClientID:     neededInRelease("OAUTH_GOOGLE_CLIENT_ID"),
		GoogleClientSecret: neededInRelease("OAUTH_GOOGLE_CLIENT_SECRET"),
		MailHost:           os.Getenv("MAIL_HOST"),
		Port:               cmp.Or(os.Getenv("PORT"), "8080"),
		TrustedProxies:     strings.FieldsFunc(os.Getenv("TRUSTED_PROXIES"), func(r rune) bool { return r == ',' || r == ' ' }),
	}
	if env.MailHost != "" {
		mailPort, env.AppMail, env.AppPassword = required("MAIL_PORT"), required("APP_MAIL"), required("APP_PASSWORD")
	} else {
		env.ResendAPIKey, env.MailFrom = neededInRelease("RESEND_API_KEY"), neededInRelease("MAIL_FROM")
	}
	if len(missing) > 0 {
		return Environment{}, fmt.Errorf("missing settings: %s (run from the server folder, where .env lives)", strings.Join(missing, ", "))
	}
	if !isOrigin(env.ClientOrigin) {
		return Environment{}, errors.New("CLIENT_ORIGIN must look like http://localhost:4200, with nothing after the port")
	}
	if !isOrigin(env.ServerOrigin) {
		return Environment{}, errors.New("SERVER_ORIGIN must look like http://localhost:8080, with nothing after the port")
	}
	if len(env.AccessTokenSecret) < 32 {
		return Environment{}, errors.New("ACCESS_TOKEN_SECRET must be at least 32 characters: generate one with openssl rand -hex 32")
	}
	var err error
	env.EncryptionKey, err = hex.DecodeString(encryptionKey)
	if err != nil || len(env.EncryptionKey) != 32 {
		return Environment{}, errors.New("ENCRYPTION_KEY must be 64 characters from 0-9 and a-f: generate one with openssl rand -hex 32")
	}
	if env.MailHost != "" {
		env.MailPort, err = strconv.Atoi(mailPort)
		if err != nil {
			return Environment{}, errors.New("MAIL_PORT must be a number, such as 465")
		}
	}
	return env, nil
}

func isOrigin(address string) bool {
	parsed, err := url.Parse(address)
	return err == nil && parsed.Host != "" && address == parsed.Scheme+"://"+parsed.Host
}
