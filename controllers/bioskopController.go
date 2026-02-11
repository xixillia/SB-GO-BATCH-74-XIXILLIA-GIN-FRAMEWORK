package controllers

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Bioskop struct {
	ID     string  `json:"id"`
	Nama   string  `json:"nama" binding:"required"`
	Lokasi string  `json:"lokasi" binding:"required"`
	Rating float64 `json:"rating"`
}

var BioskopData = []Bioskop{}

// Buat endpoint POST /bioskop untuk menambahkan bioskop baru ke dalam database. Validasi bahwa Nama dan Lokasi tidak boleh kosong.'
func CreateBioskop(ctx *gin.Context, db *sql.DB) {
	var newBioskop Bioskop
	if err := ctx.ShouldBindJSON(&newBioskop); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Nama dan Lokasi tidak boleh kosong",
		})
		return
	}

	newBioskop.ID = fmt.Sprintf("b%d", len(BioskopData)+1)

	sqlStatement := `INSERT INTO bioskop (id, nama, lokasi, rating) VALUES ($1, $2, $3, $4)`

	_, err := db.Exec(sqlStatement, newBioskop.ID, newBioskop.Nama, newBioskop.Lokasi, newBioskop.Rating)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Bioskop berhasil disimpan ke database",
		"data":    newBioskop,
	})
}
