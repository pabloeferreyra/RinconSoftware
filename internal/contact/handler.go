package contact

import (
	"encoding/json"
	"net/http"
	"strings"

	"log"
	"net/mail"
)

type Request struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Type    string `json:"tipo"`
	Message string `json:"message"`
}

type Response struct {
	Message string `json:"message"`
}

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

	if err := sendEmail(req); err != nil {
		log.Printf("Error enviando consulta: %v", err)
		http.Error(w, "No se pudo enviar el mensaje", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{
		Message: "¡Gracias! Tu mensaje fue enviado correctamente.",
	})
}
