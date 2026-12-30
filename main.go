package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"github.com/joho/godotenv"
)

type Locations struct {
	Id             int    `json:"id"`
	Name           string `json:"name"`
	City           string `json:"city"`
	State          string `json:"state"`
	Photo          string `json:"photo"`
	AvailableUnits int    `json:"availableUnits"`
	Wifi           bool   `json:"wifi"`
	Laundry        bool   `json:"laundry"`
}

type UserInfos struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Mail      string `json:"mail"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Not found .env file")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	appHost := os.Getenv("APP_HOST")
	appPort := os.Getenv("APP_PORT")

	dns := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost,
		dbPort,
		dbUser,
		dbPassword,
		dbName,
	)

	db, err := sql.Open("postgres", dns)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Verify the connection is alive
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/locations", func(c *gin.Context) {
		// var s_l locations
		rows, err := db.QueryContext(c.Request.Context(), "SELECT * FROM tb_house_info")

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		defer rows.Close()

		houseinfos := make([]Locations, 0)
		for rows.Next() {
			var h Locations
			err := rows.Scan(
				&h.Id,
				&h.Name,
				&h.City,
				&h.State,
				&h.Photo,
				&h.AvailableUnits,
				&h.Wifi,
				&h.Laundry,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
				return
			}
			houseinfos = append(houseinfos, h)

		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
			return
		}
		c.JSON(http.StatusOK, houseinfos)
	})

	r.GET("/locations/:id", func(c *gin.Context) {
		var h Locations
		err := db.QueryRowContext(c.Request.Context(), "SELECT * FROM tb_house_info WHERE id = $1", c.Param("id")).Scan(
			&h.Id,
			&h.Name,
			&h.City,
			&h.State,
			&h.Photo,
			&h.AvailableUnits,
			&h.Wifi,
			&h.Laundry,
		)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		c.JSON(http.StatusOK, h)
	})

	r.POST("/locations", func(c *gin.Context) {
		var body UserInfos
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		query := `
			INSERT INTO tb_user_info (mail, first_name, last_name)
			VALUES ($1, $2, $3)
			RETURNING mail
		`

		var mail string

		err := db.QueryRowContext(c.Request.Context(), query, body.Mail, body.FirstName, body.LastName).Scan(&mail)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "insert failed"})
			return
		}

		c.JSON(http.StatusCreated, r)

	})

	r.Run(appHost + ":" + appPort)
}
