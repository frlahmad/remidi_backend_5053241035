CREATE TABLE courts (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE bookings (
    id            SERIAL PRIMARY KEY,
    court_id      INT  NOT NULL REFERENCES courts(id),
    customer_name TEXT NOT NULL,
    booking_date  DATE NOT NULL,
    start_hour    INT  NOT NULL CHECK (start_hour BETWEEN 0 AND 23),
    UNIQUE (court_id, booking_date, start_hour)
);

INSERT INTO courts (name) VALUES ('Lapangan A'), ('Lapangan B');
