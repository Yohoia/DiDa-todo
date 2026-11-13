package service

import (
	"context"
	"github.com/resend/resend-go/v4"
)

func ResendMailer(key, from string) func(context.Context, string, string) error {
	return resendMailer(resend.NewClient(key), from)
}

func resendMailer(client *resend.Client, from string) mailer {
	return func(ctx context.Context, email, code string) error {
		_, err := client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
			From: from, To: []string{email}, Subject: verificationEmailSubject,
			Html: verificationEmailHTML(code), Text: verificationEmailText(code),
			Attachments: []*resend.Attachment{{
				Content: verificationWordmark, Filename: "dida-wordmark.png",
				ContentType: "image/png", ContentId: "dida-wordmark",
			}},
		})
		return err
	}
}
