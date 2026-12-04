package contact

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"
)

type Request struct {
	Website string `json:"website"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Type    string `json:"tipo"`
	Message string `json:"message"`
}

type Response struct {
	Message string `json:"message"`
}

const (
	rateLimitRequests = 3
	rateLimitWindow   = 10 * time.Minute
)

type rateLimitEntry struct {
	Count     int
	ExpiresAt time.Time
}

var (
	rateLimitMu sync.Mutex
	rateLimits  = make(map[string]rateLimitEntry)
)

func Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10*1024)

	var req Request

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}

	// Honeypot: si está completo, probablemente sea un bot.
	if strings.TrimSpace(req.Website) != "" {
		writeSuccess(w)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Type = strings.TrimSpace(req.Type)
	req.Message = strings.TrimSpace(req.Message)

	if req.Name == "" || req.Email == "" || req.Message == "" {
		http.Error(w, "Completá los campos obligatorios", http.StatusBadRequest)
		return
	}

	address, err := mail.ParseAddress(req.Email)
	if err != nil || address.Address != req.Email {
		http.Error(w, "El correo electrónico no es válido", http.StatusBadRequest)
		return
	}

	// Limitar los envíos por IP.
	ip := clientIP(r)

	if !allowRequest(ip) {
		http.Error(
			w,
			"Alcanzaste el límite de envíos. Intentá nuevamente dentro de unos minutos.",
			http.StatusTooManyRequests,
		)
		return
	}

	if err := sendEmail(req); err != nil {
		log.Printf("Error enviando consulta: %v", err)
		http.Error(w, "No se pudo enviar el mensaje", http.StatusInternalServerError)
		return
	}

	writeSuccess(w)
}

func allowRequest(ip string) bool {
	rateLimitMu.Lock()
	defer rateLimitMu.Unlock()

	now := time.Now()

	entry, exists := rateLimits[ip]

	if exists && now.Before(entry.ExpiresAt) {
		if entry.Count >= rateLimitRequests {
			return false
		}

		entry.Count++
		rateLimits[ip] = entry
		return true
	}

	rateLimits[ip] = rateLimitEntry{
		Count:     1,
		ExpiresAt: now.Add(rateLimitWindow),
	}

	// Limpiar entradas vencidas.
	for key, value := range rateLimits {
		if now.After(value.ExpiresAt) {
			delete(rateLimits, key)
		}
	}

	return true
}

func clientIP(r *http.Request) string {
	// Traefik establece X-Forwarded-For al recibir la petición.
	// La aplicación debe estar accesible únicamente a través
	// del proxy de confianza para utilizar esta cabecera.
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ip := strings.TrimSpace(strings.Split(forwarded, ",")[0])
		if net.ParseIP(ip) != nil {
			return ip
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}

	return r.RemoteAddr
}

func writeSuccess(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{
		Message: "¡Gracias! Tu mensaje fue enviado correctamente.",
	})
}
