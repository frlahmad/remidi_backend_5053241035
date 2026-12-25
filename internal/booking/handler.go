package booking

import(
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Handler struct{
	service *Service
}

func NewHandler(service *Service) *Handler{
	return &Handler{service: service}
}

func (h *Handler) ListCourts(w http.ResponseWriter, r *http.Request){
	courts, err := h.service.ListCourts(r.Context())
	if err != nil{
		writeError(w, err)
		return 
	}
	writeJSON(w, http.StatusOK, courts)
} 

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CourtID      int    `json:"court_id"`
		CustomerName string `json:"customer_name"`
		BookingDate  string `json:"booking_date"`
		StartHour    *int   `json:"start_hour"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.StartHour == nil {
		writeError(w, ErrInvalid)
		return
	}
	b, err := h.service.CreateBooking(r.Context(), Booking{
		CourtID:      req.CourtID,
		CustomerName: req.CustomerName,
		BookingDate:  req.BookingDate,
		StartHour:    *req.StartHour,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *Handler) GetBooking(w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil{
		writeError(w, ErrInvalid)
		return
	}
	b, err := h.service.GetBooking(r.Context(), id)
	if err != nil{
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func writeJSON(w http.ResponseWriter, status int, data any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil{
		log.Println(err)
	}
}

func writeError(w http.ResponseWriter, err error){
	status, message := http.StatusInternalServerError, "kesalahan server"
	switch{
	case errors.Is(err, ErrInvalid):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, ErrSlotTaken):
		status, message = http.StatusConflict, err.Error()
	default:
		log.Println(err)
	}
	writeJSON(w, status, map[string]string{"error": message})
}