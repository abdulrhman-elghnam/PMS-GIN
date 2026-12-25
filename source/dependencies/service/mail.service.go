package service

import (
	"cmp"
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/resend/resend-go/v4"
)

const mailTimeout = 10 * time.Second

type Mail struct {
	client *resend.Client
	from   string
}

type Letter struct {
	To          string
	Subject     string
	Text        string
	Code        string
	Button      string
	Link        string
	Note        string
	RightToLeft bool
}

var page = template.Must(template.New("mail").Parse(`<!DOCTYPE html>
<html dir="{{if .RightToLeft}}rtl{{else}}ltr{{end}}">
<body style="font:16px/1.5 sans-serif;color:#14211c">
<p style="white-space:pre-line">{{.Text}}</p>
{{if .Code}}<p style="font-size:32px;font-weight:600;letter-spacing:8px">{{.Code}}</p>
{{end}}{{if .Link}}<p><a href="{{.Link}}" style="display:inline-block;padding:10px 16px;border-radius:8px;background:#0f5c46;color:#ffffff;text-decoration:none">{{.Button}}</a></p>
{{end}}<p style="color:#66756e">{{.Note}}</p>
</body>
</html>
`))

func NewMail(apiKey, from string) (Mail, error) {
	if apiKey == "" {
		return Mail{}, nil
	}
	if _, err := mail.ParseAddress(from); err != nil {
		return Mail{}, errors.New("MAIL_FROM must look like Task Management <tasks@example.com>")
	}
	return Mail{resend.NewCustomClient(&http.Client{Timeout: mailTimeout}, apiKey), from}, nil
}

func (m Mail) Send(ctx context.Context, letter Letter) error {
	if m.client == nil {
		return errors.New("email is off: RESEND_API_KEY is not set")
	}
	var html strings.Builder
	if err := page.Execute(&html, letter); err != nil {
		return err
	}
	_, err := m.client.Emails.SendWithContext(context.WithoutCancel(ctx), &resend.SendEmailRequest{
		From:    m.from,
		To:      []string{letter.To},
		Subject: letter.Subject,
		Html:    html.String(),
		Text:    letter.Text + "\n\n" + cmp.Or(letter.Code, letter.Link) + "\n\n" + letter.Note + "\n",
	})
	return err
}
