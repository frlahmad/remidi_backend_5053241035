# API Booking Lapangan

## Menjalankan
    docker compose up -d
    go get github.com/jackc/pgx/v5
    go mod tidy
    go run .

## Melihat isi database
    docker compose exec db psql -U app -d booking -c "SELECT * FROM bookings;"

## Mengulang dari database kosong
    docker compose down -v

## Uji dengan curl (bash)
    curl.exe -i localhost:8080/courts

    # 201, jika dikirim ulang menjadi 409
    Set-Content body.json '{"court_id":1,"customer_name":"Budi","booking_date":"2027-01-10","start_hour":19}'
    curl.exe -i -X POST localhost:8080/bookings -d "@body.json"
    curl.exe -i -X POST localhost:8080/bookings -d "@body.json"
    
    # 404
    curl.exe -i localhost:8080/bookings/999
