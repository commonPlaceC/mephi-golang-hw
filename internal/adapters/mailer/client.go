package mailer

import (
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

type Client struct {
	host string
	port int
	user string
	pass string
}

func NewClient(host string, port int, user, pass string) *Client {
	return &Client{host: host, port: port, user: user, pass: pass}
}

func (c *Client) SendPaymentNotification(to string, amount float64) error {
	if c.user == "" || c.pass == "" {
		logrus.Warn("SMTP credentials not configured, skipping email")
		return nil
	}

	content := fmt.Sprintf(`
		<h1>Спасибо за оплату!</h1>
		<p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
	`, amount)

	m := mail.NewMessage()
	m.SetHeader("From", c.user)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Платеж успешно проведен")
	m.SetBody("text/html", content)

	d := mail.NewDialer(c.host, c.port, c.user, c.pass)
	d.TLSConfig = &tls.Config{
		ServerName:         c.host,
		InsecureSkipVerify: false,
	}

	if err := d.DialAndSend(m); err != nil {
		logrus.WithError(err).Error("SMTP error")
		return fmt.Errorf("email sending failed: %w", err)
	}

	logrus.WithField("to", to).Info("payment email sent")
	return nil
}
