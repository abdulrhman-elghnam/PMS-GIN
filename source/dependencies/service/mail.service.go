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
	smtp "github.com/wneessen/go-mail"
)

const (
	mailSender  = "Project Management System"
	mailTimeout = 10 * time.Second
)

type Mail struct {
	deliver func(ctx context.Context, letter Letter, html, text string) error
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

func NewMailboxMail(host string, port int, address, password string) (Mail, error) {
	if _, err := mail.ParseAddress(address); err != nil {
		return Mail{}, errors.New("APP_MAIL must be an email address")
	}
	encryption := smtp.WithTLSPolicy(smtp.TLSMandatory)
	if port == smtp.DefaultPortSSL {
		encryption = smtp.WithSSL()
	}
	client, err := smtp.NewClient(host, smtp.WithPort(port), encryption, smtp.WithTimeout(mailTimeout),
		smtp.WithSMTPAuth(smtp.SMTPAuthAutoDiscover), smtp.WithUsername(address), smtp.WithPassword(password))
	if err != nil {
		return Mail{}, err
	}
	return Mail{func(ctx context.Context, letter Letter, html, text string) error {
		message := smtp.NewMsg()
		if err := errors.Join(message.FromFormat(mailSender, address), message.To(letter.To)); err != nil {
			return err
		}
		message.Subject(letter.Subject)
		message.SetBodyString(smtp.TypeTextPlain, text)
		message.AddAlternativeString(smtp.TypeTextHTML, html)
		return client.DialAndSendWithContext(ctx, message)
	}}, nil
}

func NewResendMail(apiKey, from string) (Mail, error) {
	if apiKey == "" {
		return Mail{}, nil
	}
	if _, err := mail.ParseAddress(from); err != nil {
		return Mail{}, errors.New("MAIL_FROM must look like Task Management <tasks@example.com>")
	}
	client := resend.NewCustomClient(&http.Client{Timeout: mailTimeout}, apiKey)
	return Mail{func(ctx context.Context, letter Letter, html, text string) error {
		_, err := client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
			From:    from,
			To:      []string{letter.To},
			Subject: letter.Subject,
			Html:    html,
			Text:    text,
		})
		return err
	}}, nil
}

func (m Mail) Send(ctx context.Context, letter Letter) error {
	if m.deliver == nil {
		return errors.New("email is off: MAIL_HOST and RESEND_API_KEY are not set")
	}
	var html strings.Builder
	if err := page.Execute(&html, letter); err != nil {
		return err
	}
	text := letter.Text + "\n\n" + cmp.Or(letter.Code, letter.Link) + "\n\n" + letter.Note + "\n"
	return m.deliver(context.WithoutCancel(ctx), letter, html.String(), text)
}
