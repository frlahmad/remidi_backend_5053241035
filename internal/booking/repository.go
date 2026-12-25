package booking

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db : db}
}

func (r *Repository) ListCourts(ctx context.Context) ([]Court, error){
	rows, err := r.db.Query(ctx, `SELECT id, name FROM courts ORDER BY id`)
	if err!= nil{
		return nil, err
	}
	defer rows.Close()

	courts := []Court{}
	for rows.Next(){
		var c Court
		if err := rows.Scan(&c.ID, &c.Name); err != nil{
			return nil, err
		}
		courts = append(courts, c)
	}
	return courts, rows.Err()
}

func (r *Repository) GetBooking(ctx context.Context, id int) (Booking, error){
	var b Booking
	err := r.db.QueryRow(ctx, `SELECT id, court_id, customer_name, booking_date::text, start_hour FROM bookings WHERE id = $1`, id). Scan(&b.ID, &b.CourtID, &b.CustomerName, &b.BookingDate, &b.StartHour)
	if errors.Is(err, pgx.ErrNoRows){
		return b, ErrNotFound
	}
	return b, err
}

func (r *Repository) Create(ctx context.Context, b Booking) (Booking, error){
	err := r.db.QueryRow(ctx, `INSERT INTO bookings (court_id, customer_name, booking_date, start_hour)VALUES ($1, $2, $3::text::date, $4) RETURNING id`, b.CourtID, b.CustomerName, b.BookingDate, b.StartHour).Scan(&b.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr){
		switch pgErr.Code {
		case "23505":
			return b, ErrSlotTaken
		case "23503":
			return b, ErrNotFound
		}
	}
	return b, err
}
