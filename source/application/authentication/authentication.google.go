package authentication

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
	shared "app/source/dependencies/service"
)

const (
	googleFailed       = "failed"
	googleEmailInDoubt = "email"

	maxNameLength = 100
)

var (
	errCancelled    = errors.New("cancelled at Google")
	errEmailInDoubt = errors.New("the email address may belong to someone else")
)

type googleVisit struct {
	shared.GoogleVisit
	Next string `json:"next"`
}

func (s service) goToGoogle(ctx context.Context, next string) (address, sealed string) {
	address, visit, err := s.google.Visit()
	if err == nil {
		sealed, err = s.sealVisit(googleVisit{visit, next})
	}
	if err != nil {
		slog.WarnContext(ctx, "not sent to Google", "error", err)
		return s.signInPage(googleFailed, next), ""
	}
	return address, sealed
}

func (s service) returnFromGoogle(ctx context.Context, sealed string, answer googleAnswer) (started session, address string) {
	visit, err := s.openVisit(sealed)
	if err == nil {
		started, err = s.signInWithGoogle(ctx, visit, answer)
	}
	switch {
	case err == nil:
		return started, s.clientOrigin + cmp.Or(visit.Next, "/")
	case errors.Is(err, errCancelled):
		return session{}, s.signInPage("", visit.Next)
	case errors.Is(err, errEmailInDoubt):
		return session{}, s.signInPage(googleEmailInDoubt, visit.Next)
	}
	slog.WarnContext(ctx, "signing in with Google failed", "error", err)
	return session{}, s.signInPage(googleFailed, visit.Next)
}

func (s service) sealVisit(visit googleVisit) (string, error) {
	encoded, err := json.Marshal(visit)
	return s.security.Encrypt(string(encoded)), err
}

func (s service) openVisit(sealed string) (visit googleVisit, err error) {
	opened, err := s.security.Decrypt(sealed)
	if err != nil {
		return visit, errors.New("this browser has no open visit to Google, or it took too long")
	}
	return visit, json.Unmarshal([]byte(opened), &visit)
}

func (s service) signInWithGoogle(ctx context.Context, visit googleVisit, answer googleAnswer) (session, error) {
	if answer.State != visit.State {
		return session{}, errors.New("this answer belongs to another visit to Google")
	}
	switch answer.Error {
	case "":
	case "access_denied":
		return session{}, errCancelled
	default:
		return session{}, errors.New(answer.Error)
	}
	person, err := s.google.Person(ctx, visit.GoogleVisit, answer.Code)
	if err != nil {
		return session{}, err
	}

	var started session
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := accountFor(tx, person)
		if err != nil {
			return err
		}
		if !user.IsActive() {
			return errors.New("the account is deactivated")
		}
		started, err = s.start(tx, user)
		return err
	})
	return started, err
}

func accountFor(tx *gorm.DB, person shared.GooglePerson) (model.User, error) {
	var user model.User
	err := tx.Limit(1).Find(&user, "google_id = ?", person.ID).Error
	if err != nil || user.ID != uuid.Nil {
		return user, err
	}
	if !person.EmailVerified {
		return user, errEmailInDoubt
	}
	if err := tx.Limit(1).Find(&user, "email = ?", person.Email).Error; err != nil {
		return user, err
	}
	if user.ID == uuid.Nil {
		user = model.User{Email: person.Email, FullName: nameOf(person), GoogleID: &person.ID}
		return user, tx.Create(&user).Error
	}
	if user.GoogleID != nil || !person.EmailIsAtGoogle() {
		return user, errEmailInDoubt
	}
	return user, tx.Model(&user).Update("google_id", person.ID).Error
}

func nameOf(person shared.GooglePerson) string {
	mailbox, _, _ := strings.Cut(person.Email, "@")
	name := []rune(cmp.Or(strings.TrimSpace(person.Name), mailbox))
	return string(name[:min(len(name), maxNameLength)])
}

func (s service) signInPage(problem, next string) string {
	query := url.Values{}
	if problem != "" {
		query.Set("google", problem)
	}
	if next != "" {
		query.Set("next", next)
	}
	return s.clientOrigin + "/sign-in?" + query.Encode()
}
