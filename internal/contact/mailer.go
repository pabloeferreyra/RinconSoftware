
package contact

import (
	"bytes"
	"fmt"
	"mime"
	"net/smtp"
	"os"
	"strings"
)

func sendEmail(req Request) error {
	host := getEnv("SMTP_HOST", "mailserver")
	port := getEnv("SMTP_PORT", "587")
	username := os.Getenv("SMTP_USERNAME")
	password := os.Getenv("SMTP_PASSWORD")
	from := getEnv("SMTP_FROM", "pablo@rinconsoftware.cloud")
	to := getEnv("CONTACT_TO", "ventas@rinconsoftware.cloud")

	if username == "" || password == "" {
		return fmt.Errorf("faltan las credenciales SMTP")
	}

	subject := mime.QEncoding.Encode(
		"UTF-8",
		"Nueva consulta desde Rincon Software",
	)

	var message bytes.Buffer

	message.WriteString("From: " + from + "\r\n")
	message.WriteString("To: " + to + "\r\n")
	message.WriteString("Reply-To: " + req.Email + "\r\n")
	message.WriteString("Subject: " + subject + "\r\n")
	message.WriteString("MIME-Version: 1.0\r\n")
	message.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	message.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	message.WriteString("\r\n")

	fmt.Fprintf(&message,
		"Nueva consulta desde la web de Rincon Software\n\n"+
			"Nombre: %s\n"+
			"Email: %s\n"+
			"Teléfono: %s\n"+
			"Tipo de consulta: %s\n\n"+
			"Mensaje:\n%s\n",
		req.Name,
		req.Email,
		req.Phone,
		req.Type,
		req.Message,
	)

	auth := smtp.PlainAuth("", username, password, host)

	return smtp.SendMail(
		host+":"+port,
		auth,
		from,
		[]string{to},
		message.Bytes(),
	)
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
