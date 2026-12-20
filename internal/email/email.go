package email

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"text/template"

	"miniflux-digest/internal/config"
	"miniflux-digest/internal/models"
	"miniflux-digest/internal/templates"

	"github.com/wneessen/go-mail"
)

type EmailServiceImpl struct {
	EmailTemplate *template.Template
}

func (s *EmailServiceImpl) Send(smtpConfig config.ConfigSmtp, digestConfig config.ConfigDigest, overviewFile *os.File, groupedEntryFiles []*os.File, data *models.OverviewTemplateData) error {
	message := mail.NewMsg()
	clientOpts := []mail.Option{
		mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
		mail.WithPort(smtpConfig.Port),
		mail.WithUsername(smtpConfig.User),
		mail.WithPassword(smtpConfig.Password),
	}
	if smtpConfig.SSL {
		clientOpts = append(clientOpts, mail.WithSSL())
	}
	client, err := mail.NewClient(smtpConfig.Host, clientOpts...)
	if err != nil {
		return err
	}

	if err := message.From(digestConfig.Email.From); err != nil {
		return err
	}
	if err := message.To(digestConfig.Email.To); err != nil {
		return err
	}

	message.Subject(fmt.Sprintf("%s - %s", digestConfig.Title, data.GeneratedDate.Format("January 2, 2006")))
	body, attachments, err := s.prepareDigest(digestConfig, groupedEntryFiles, data)
	if err != nil {
		return err
	}
	message.SetBodyString(mail.TypeTextPlain, body)
	for _, file := range attachments {
		message.AttachFile(file.Name(), mail.WithFileContentType("text/html"))
	}

	log.Printf("SMTP: connecting to %s:%d (ssl=%v)...", smtpConfig.Host, smtpConfig.Port, smtpConfig.SSL)
	if err := client.DialAndSend(message); err != nil {
		return err
	}
	log.Printf("SMTP: email sent successfully to %s", digestConfig.Email.To)
	return nil
}

func (s *EmailServiceImpl) prepareDigest(digestConfig config.ConfigDigest, groupedEntryFiles []*os.File, data *models.OverviewTemplateData) (string, []*os.File, error) {
	var overviewURL string
	if len(data.Entries) > 0 {
		overviewURL = fmt.Sprintf("%s/archive/%s/%s/index.html", digestConfig.Host, data.DigestSlug, data.GeneratedDate.Format("2006-01-02"))
	}
	attachmentsEnabled := digestConfig.Email.AttachFiles == nil || *digestConfig.Email.AttachFiles
	emailData := templates.EmailTemplateData{
		OverviewTemplateData: *data,
		URL:                  overviewURL,
		AttachmentHint:       attachmentsEnabled,
	}
	var body bytes.Buffer
	if err := s.EmailTemplate.Execute(&body, emailData); err != nil {
		return "", nil, err
	}
	if !attachmentsEnabled {
		groupedEntryFiles = nil
	}
	return body.String(), groupedEntryFiles, nil
}
