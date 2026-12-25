package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"lapangan/internal/booking"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main(){
	url := os.Getenv("DATABASE_URL")
	if url == ""{
		url = "postgres://app:app@localhost:5544/booking?sslmode=disable"
	}

	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil{
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil{
		log.Fatal(err)
	}

	h := booking.NewHandler(booking.NewService(booking.NewRepository(db)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /courts", h.ListCourts)
	mux.HandleFunc("POST /bookings", h.CreateBooking)
	mux.HandleFunc("GET /bookings/{id}", h.GetBooking)

	log.Println("API berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
