-- +migrate Up

CREATE TABLE bioskop (
    id VARCHAR(255) PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    lokasi VARCHAR(255) NOT NULL,
    rating FLOAT
);
