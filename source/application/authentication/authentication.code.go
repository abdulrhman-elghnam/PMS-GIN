package authentication

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/dependencies/exception"
	shared "app/source/dependencies/service"
	"app/source/language"
)

const (
	forRegistration = "register"
	forPassword     = "password"
)

func (s service) sendRegistrationCode(ctx context.Context, email string, chosen language.Language) error {
	var owner model.User
	if err := s.db.WithContext(ctx).Limit(1).Find(&owner, "email = ?", email).Error; err != nil {
		return err
	}
	if owner.ID != uuid.Nil {
		return s.send(ctx, chosen, shared.Letter{
			To:      owner.Email,
			Subject: language.AccountExistsSubject.In(chosen),
			Text:    language.AccountExistsText.In(chosen),
			Button:  language.AccountExistsButton.In(chosen),
			Link:    s.clientOrigin + "/sign-in",
			Note:    language.AccountNote.In(chosen),
		})
	}
	return s.sendCode(ctx, chosen, forRegistration, email, language.RegistrationCodeSubject, language.RegistrationCodeText)
}

func (s service) sendPasswordCode(ctx context.Context, email string, chosen language.Language) error {
	user, err := s.activeUser(ctx, email)
	if err != nil {
		return err
	}
	if user.ID == uuid.Nil {
		return s.send(ctx, chosen, shared.Letter{
			To:      email,
			Subject: language.AccountMissingSubject.In(chosen),
			Text:    language.AccountMissingText.In(chosen),
			Button:  language.AccountMissingButton.In(chosen),
			Link:    s.clientOrigin + "/register",
			Note:    language.AccountNote.In(chosen),
		})
	}
	return s.sendCode(ctx, chosen, forPassword, user.Email, language.PasswordCodeSubject, language.PasswordCodeText)
}

func (s service) sendCode(ctx context.Context, chosen language.Language, purpose, email string, subject, text language.Message) error {
	code, err := s.codes.Create(ctx, purpose, email)
	if err != nil {
		return err
	}
	return s.send(ctx, chosen, shared.Letter{
		To:      email,
		Subject: subject.With(code).In(chosen),
		Text:    text.In(chosen),
		Code:    code,
		Note:    language.CodeNote.With(int(shared.CodeLifetime.Minutes())).In(chosen),
	})
}

func (s service) send(ctx context.Context, chosen language.Language, letter shared.Letter) error {
	letter.RightToLeft = chosen == language.Arabic
	err := s.mail.Send(ctx, letter)
	if err == nil {
		return nil
	}
	if s.debugging {
		slog.WarnContext(ctx, "email not sent, so read it here", "to", letter.To, "subject", letter.Subject, "error", err)
		return nil
	}
	slog.ErrorContext(ctx, "email not sent", "error", err)
	return exception.Unavailable(language.EmailNotSent)
}

func (s service) activeUser(ctx context.Context, email string) (user model.User, err error) {
	err = s.db.WithContext(ctx).Limit(1).Find(&user, "email = ? AND deactivated_at IS NULL", email).Error
	return user, err
}

func wrongCode() error {
	wrong := exception.BadRequest(language.CodeWrong)
	wrong.Fields = map[string]string{"code": "wrong"}
	return wrong
}
