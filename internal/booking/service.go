package booking

import(
	"context"
	"math"
	"strings"
	"time"
)

type Service struct{
	repo *Repository
}

func NewService(repo *Repository) *Service{
	return &Service {repo: repo}
}

func (s *Service) ListCourts(ctx context.Context) ([]Court, error){
	return s.repo.ListCourts(ctx)
}

func (s *Service) GetBooking(ctx context.Context, id int) (Booking, error){
	if id < 1 || id > math.MaxInt32{
		return Booking{}, ErrNotFound
	}
	return s.repo.GetBooking(ctx, id)
}

func (s *Service) CreateBooking(ctx context.Context, b Booking) (Booking, error){
	b.CustomerName = strings.TrimSpace(b.CustomerName)
	if b.CourtID < 1 || b.CourtID > math.MaxInt32 || b.CustomerName == "" || b.StartHour < 0 || b.StartHour > 23{
		return Booking{}, ErrInvalid
	}
	if _, err := time.Parse("2006-01-02", b.BookingDate); err != nil{
		return Booking{}, ErrInvalid
	}
	return s.repo.Create(ctx, b)
}
