package smtp

import (
	"bank-api/internal/pkg/logger"
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
)

func SendPaymentEmail(toEmail string, amount float64) error {
	m := mail.NewMessage()
	m.SetHeader("From", "noreply@bank.com")
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Уведомление о платеже")
	m.SetBody("text/html", fmt.Sprintf("<h1>Платеж успешен!</h1><p>Сумма: %.2f RUB</p>", amount))

	d := mail.NewDialer("smtp.example.com", 587, "user", "pass")
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	if err := d.DialAndSend(m); err != nil {
		logger.Log.Errorf("SMTP error: %v", err)
		return err
	}
	return nil
}
