package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

type SensorData struct {
	ID          int     `json:"id"`
	PlantID     int     `json:"plant_id"`
	Temperature float64 `json:"temperature"`
	GasLevel    float64 `json:"gas_level"`
}

var db *sql.DB

func main() {
	// 1. Connect to Shared Database
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" { dbHost = "localhost" }
	
	connStr := fmt.Sprintf("user=admin password=password123 dbname=biogas_db sslmode=disable host=%s port=5432", dbHost)
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil { log.Fatal(err) }

	// 2. Create Table (Sensor Data)
	// Notice: We reference the plant_id
	for i := 0; i < 5; i++ {
		if err = db.Ping(); err == nil { break }
	}
	
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sensor_data (
		id SERIAL PRIMARY KEY,
		plant_id INT,
		temperature DECIMAL,
		gas_level DECIMAL,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil { fmt.Println("⚠️ Table creation failed:", err) }

	// 3. API
	http.HandleFunc("/sensors", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			var s SensorData
			json.NewDecoder(r.Body).Decode(&s)
			err := db.QueryRow("INSERT INTO sensor_data (plant_id, temperature, gas_level) VALUES ($1, $2, $3) RETURNING id", s.PlantID, s.Temperature, s.GasLevel).Scan(&s.ID)
			if err != nil { http.Error(w, err.Error(), 500); return }
			json.NewEncoder(w).Encode(s)
		} else {
			// GET: Fetch recent data
			rows, _ := db.Query("SELECT id, plant_id, temperature, gas_level FROM sensor_data ORDER BY id DESC LIMIT 10")
			var data []SensorData
			for rows.Next() {
				var s SensorData
				rows.Scan(&s.ID, &s.PlantID, &s.Temperature, &s.GasLevel)
				data = append(data, s)
			}
			json.NewEncoder(w).Encode(data)
		}
	})

	fmt.Println("🔋 Sensor Service running on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}