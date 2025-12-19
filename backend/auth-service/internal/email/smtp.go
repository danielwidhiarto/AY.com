package email

import (
	"log"

	"gopkg.in/gomail.v2"
)

type EmailSender struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
	FromName string
}

func NewEmailSender(host string, port int, username, password, fromName string) *EmailSender {
	return &EmailSender{
		SMTPHost: host,
		SMTPPort: port,
		Username: username,
		Password: password,
		FromName: fromName,
	}
}

func (e *EmailSender) SendVerificationCode(toEmail string, code string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", e.Username)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Your Verification Code - AY.com")
	m.SetBody("text/html",
		"Hi there!<br><br>Your verification code is: <b>"+code+"</b><br><br>Code expires in 5 minutes.")
	d := gomail.NewDialer(e.SMTPHost, e.SMTPPort, e.Username, e.Password)
	if err := d.DialAndSend(m); err != nil {
		log.Println("Error sending email:", err)
		return err
	}
	log.Println("Verification email sent to", toEmail)
	return nil
}

// —————— Baru: kirim email apa saja ——————
func (e *EmailSender) SendEmail(toEmail, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", e.Username)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", body)
	d := gomail.NewDialer(e.SMTPHost, e.SMTPPort, e.Username, e.Password)
	if err := d.DialAndSend(m); err != nil {
		log.Println("Error sending email:", err)
		return err
	}
	log.Printf("Email sent to %s: %s\n", toEmail, subject)
	return nil
}
