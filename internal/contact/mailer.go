package contact

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"mime"
	"net/smtp"
	"os"
	"strings"
	"time"
	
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
	message.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	message.WriteString("Message-ID: <" + generateMessageID() + ">\r\n")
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

	client, err := smtp.Dial(host + ":" + port)
	if err != nil {
		return fmt.Errorf("conectando al SMTP: %w", err)
	}
	defer client.Close()

	tlsConfig := &tls.Config{
		ServerName: getEnv(
			"SMTP_TLS_SERVER_NAME",
			"mail.rinconsoftware.cloud",
		),
		MinVersion: tls.VersionTLS12,
	}

	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("iniciando STARTTLS: %w", err)
	}

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("autenticando SMTP: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("estableciendo remitente: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("estableciendo destinatario: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("iniciando mensaje: %w", err)
	}

	if _, err := writer.Write(message.Bytes()); err != nil {
		writer.Close()
		return fmt.Errorf("escribiendo mensaje: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("finalizando mensaje: %w", err)
	}

	if err := client.Quit(); err != nil {
		return fmt.Errorf("cerrando sesión SMTP: %w", err)
	}

	return nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func generateMessageID() string {
	return fmt.Sprintf(
		"%d.%s@rinconsoftware.cloud",
		time.Now().UnixNano(),
		"contact",
	)
}
