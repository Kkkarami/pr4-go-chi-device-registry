package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"pr4-go-chi-device-registry/internal/domain"
	"pr4-go-chi-device-registry/internal/repository"
)

type DeviceHandler struct {
	repo repository.DeviceRepository
}

func NewDeviceHandler(repo repository.DeviceRepository) *DeviceHandler {
	return &DeviceHandler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func generateID() (string, error) {
	bytes := make([]byte, 8)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return "dev-" + hex.EncodeToString(bytes), nil
}

func (h *DeviceHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	devices := h.repo.GetAll()
	writeJSON(w, http.StatusOK, devices)
}

func (h *DeviceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	device, exists := h.repo.GetByID(id)
	if !exists {
		writeError(w, http.StatusNotFound, "Device not found")
		return
	}

	writeJSON(w, http.StatusOK, device)
}

func (h *DeviceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var device domain.Device

	if err := json.NewDecoder(r.Body).Decode(&device); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	device.Name = strings.TrimSpace(device.Name)
	device.IPAddress = strings.TrimSpace(device.IPAddress)
	device.Type = strings.TrimSpace(device.Type)

	if device.Name == "" || device.IPAddress == "" || device.Type == "" {
		writeError(w, http.StatusBadRequest, "Name, ip_address and type are required")
		return
	}

	id, err := generateID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate device ID")
		return
	}

	device.ID = id
	device.UpdatedAt = time.Now()

	if device.Status == "" {
		device.Status = "offline"
	}

	if err := h.repo.Create(device); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create device")
		return
	}

	writeJSON(w, http.StatusCreated, device)
}

func (h *DeviceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var device domain.Device

	if err := json.NewDecoder(r.Body).Decode(&device); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	device.Name = strings.TrimSpace(device.Name)
	device.IPAddress = strings.TrimSpace(device.IPAddress)
	device.Type = strings.TrimSpace(device.Type)

	if device.Name == "" || device.IPAddress == "" || device.Type == "" {
		writeError(w, http.StatusBadRequest, "Name, ip_address and type are required")
		return
	}

	if _, exists := h.repo.GetByID(id); !exists {
		writeError(w, http.StatusNotFound, "Device not found")
		return
	}

	device.UpdatedAt = time.Now()

	if device.Status == "" {
		device.Status = "offline"
	}

	if !h.repo.Update(id, device) {
		writeError(w, http.StatusNotFound, "Device not found")
		return
	}

	updatedDevice, _ := h.repo.GetByID(id)
	writeJSON(w, http.StatusOK, updatedDevice)
}

func (h *DeviceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if !h.repo.Delete(id) {
		writeError(w, http.StatusNotFound, "Device not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}