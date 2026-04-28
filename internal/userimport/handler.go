package userimport

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

type StartRequest struct {
	ImportID int    `json:"import_id"`
	FilePath string `json:"file_path"`
	TenantID *int   `json:"tenant_id"`
}

func StartHandler(service *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request StartRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid JSON body."})
			return
		}
		if request.ImportID < 1 || request.FilePath == "" {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": "import_id and file_path are required."})
			return
		}

		go func() {
			if err := service.Process(context.Background(), request); err != nil {
				log.Printf("user import %d failed: %v", request.ImportID, err)
			}
		}()

		writeJSON(w, http.StatusAccepted, map[string]any{
			"id":     request.ImportID,
			"status": "accepted",
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := EncodeJSON(w, payload); err != nil {
		log.Printf("write json response failed: %v", err)
	}
}

func EncodeJSON(w http.ResponseWriter, payload any) error {
	encoder := json.NewEncoder(w)
	return encoder.Encode(payload)
}
