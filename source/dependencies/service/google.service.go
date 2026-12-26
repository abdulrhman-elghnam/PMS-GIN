package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	googleSignIn  = "https://accounts.google.com/o/oauth2/v2/auth"
	googleToken   = "https://oauth2.googleapis.com/token"
	googlePerson  = "https://openidconnect.googleapis.com/v1/userinfo"
	googleTimeout = 10 * time.Second
	maxPersonSize = 1 << 20
)

var errGoogleOff = errors.New("signing in with Google is off: OAUTH_GOOGLE_CLIENT_ID is not set")

type Google struct{ config *oauth2.Config }

type GoogleVisit struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
}

type GooglePerson struct {
	ID            string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Organization  string `json:"hd"`
}

func (p GooglePerson) EmailIsAtGoogle() bool {
	return p.EmailVerified && (p.Organization != "" || strings.HasSuffix(strings.ToLower(p.Email), "@gmail.com"))
}

func NewGoogle(clientID, clientSecret, returnAddress string) Google {
	if clientID == "" {
		return Google{}
	}
	return Google{&oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     oauth2.Endpoint{AuthURL: googleSignIn, TokenURL: googleToken, AuthStyle: oauth2.AuthStyleInParams},
		RedirectURL:  returnAddress,
		Scopes:       []string{"openid", "email", "profile"},
	}}
}

func (g Google) Visit() (address string, visit GoogleVisit, err error) {
	if g.config == nil {
		return "", GoogleVisit{}, errGoogleOff
	}
	visit = GoogleVisit{State: rand.Text(), Verifier: oauth2.GenerateVerifier()}
	address = g.config.AuthCodeURL(visit.State, oauth2.S256ChallengeOption(visit.Verifier), oauth2.SetAuthURLParam("prompt", "select_account"))
	return address, visit, nil
}

func (g Google) Person(ctx context.Context, visit GoogleVisit, code string) (GooglePerson, error) {
	if g.config == nil {
		return GooglePerson{}, errGoogleOff
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: googleTimeout})
	token, err := g.config.Exchange(ctx, code, oauth2.VerifierOption(visit.Verifier))
	if err != nil {
		return GooglePerson{}, err
	}
	answer, err := g.config.Client(ctx, token).Get(googlePerson)
	if err != nil {
		return GooglePerson{}, err
	}
	defer answer.Body.Close()
	if answer.StatusCode != http.StatusOK {
		return GooglePerson{}, fmt.Errorf("google answered %s", answer.Status)
	}
	var person GooglePerson
	if err := json.NewDecoder(io.LimitReader(answer.Body, maxPersonSize)).Decode(&person); err != nil {
		return GooglePerson{}, err
	}
	if person.ID == "" {
		return GooglePerson{}, errors.New("google did not say who signed in")
	}
	return person, nil
}
