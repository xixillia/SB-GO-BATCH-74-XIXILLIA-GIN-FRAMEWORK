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

// Buat endpoint POST /bioskop untuk menambahkan bioskop baru ke dalam database. Validasi bahwa Nama dan Lokasi tidak boleh kosong.'
func CreateBioskop(ctx *gin.Context, db *sql.DB) {
	var newBioskop Bioskop
	if err := ctx.ShouldBindJSON(&newBioskop); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Data",
		})
		return
	}

	if newBioskop.Nama == "" || newBioskop.Lokasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Nama dan Lokasi tidak boleh kosong",
		})
		return
	}

	var maxId int
	db.QueryRow("SELECT MAX(CAST(SUBSTRING(id FROM 2) AS INT)) FROM Bioskop").Scan(&maxId)
	newBioskop.ID = fmt.Sprintf("b%d", maxId+1)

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

func GetBioskop(ctx *gin.Context, db *sql.DB) {
	rows, err := db.Query("SELECT id, nama, lokasi, rating FROM Bioskop")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var bioskopData []Bioskop
	for rows.Next() {
		var b Bioskop

		err := rows.Scan(&b.ID, &b.Nama, &b.Lokasi, &b.Rating)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		bioskopData = append(bioskopData, b)
	}

	if bioskopData == nil {
		bioskopData = []Bioskop{}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": bioskopData,
	})
}

func UpdateBioskop(ctx *gin.Context, db *sql.DB) {
	id := ctx.Param("id")

	var updatedBioskop Bioskop
	if err := ctx.ShouldBindJSON(&updatedBioskop); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Data"})
		return
	}

	if updatedBioskop.Nama == "" || updatedBioskop.Lokasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Nama dan Lokasi tidak boleh kosong",
		})
		return
	}

	sqlStatement := `UPDATE bioskop SET nama = $2, lokasi = $3, rating = $4 WHERE id = $1`

	result, err := db.Exec(sqlStatement, id, updatedBioskop.Nama, updatedBioskop.Lokasi, updatedBioskop.Rating)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data Bioskop is not found"})
		return
	}

	updatedBioskop.ID = id
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data updated",
		"data":    updatedBioskop,
	})
}

func DeleteBioskop(ctx *gin.Context, db *sql.DB) {
	id := ctx.Param("id")

	query := `DELETE FROM Bioskop WHERE id = $1`
	_, err := db.Exec(query, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data deleted",
	})

}
