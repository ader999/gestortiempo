package main

import (
	"database/sql"
	"fmt"
	"math/rand"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func InitDB(dbFile string) error {
	var err error
	// Habilitar WAL mode y busy_timeout para prevenir bloqueos de base de datos bajo alta concurrencia (ej: múltiples navegadores reportando a la vez)
	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=5000", dbFile)
	db, err = sql.Open("sqlite3", dsn)
	if err != nil {
		return err
	}

	// Crear tablas si no existen
	queries := []string{
		`CREATE TABLE IF NOT EXISTS daily_stats (
			date TEXT PRIMARY KEY,
			duolingo_ms INTEGER DEFAULT 0,
			coddy_ms INTEGER DEFAULT 0,
			kavita_ms INTEGER DEFAULT 0,
			epizoden_ms INTEGER DEFAULT 0,
			edclub_ms INTEGER DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS unlock_codes (
			date TEXT PRIMARY KEY,
			code TEXT NOT NULL,
			generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS distraction_logs (
			date TEXT,
			domain TEXT,
			duration_ms INTEGER DEFAULT 0,
			PRIMARY KEY (date, domain)
		);`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func UpdateStats(platform string, timeMs int64, quotaMs int64, obsidianVaultPath string) (bool, error) {
	today := time.Now().Format("2002-01-02") // Formato YYYY-MM-DD
	// Espera, el formato correcto en Go para YYYY-MM-DD es "2006-01-02" !
	// ¡¡Muy importante!! En Go, el formato de fecha debe usar el tiempo de referencia "2006-01-02 15:04:05"
	today = time.Now().Format("2006-01-02")

	// Obtener tiempo previo
	var prevMs int64 = 0
	querySelect := fmt.Sprintf("SELECT %s_ms FROM daily_stats WHERE date = ?", platform)
	err := db.QueryRow(querySelect, today).Scan(&prevMs)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}

	// Insertar fila si no existe
	_, err = db.Exec("INSERT OR IGNORE INTO daily_stats (date) VALUES (?)", today)
	if err != nil {
		return false, err
	}

	// Actualizar estadísticas
	queryUpdate := fmt.Sprintf("UPDATE daily_stats SET %s_ms = %s_ms + ? WHERE date = ?", platform, platform)
	_, err = db.Exec(queryUpdate, timeMs, today)
	if err != nil {
		return false, err
	}

	newMs := prevMs + timeMs
	completedNow := prevMs < quotaMs && newMs >= quotaMs

	if completedNow {
		// Marcar en Obsidian de forma asíncrona para no bloquear la respuesta HTTP
		go func() {
			err := MarkObsidianTask(platform, obsidianVaultPath)
			if err != nil {
				fmt.Printf("⚠️ Error marcando tarea en Obsidian: %v\n", err)
			} else {
				fmt.Printf("👁️ Tarea %s marcada en Obsidian.\n", platform)
			}
		}()
	}

	return completedNow, nil
}

func GetTodayStats() (map[string]int64, error) {
	today := time.Now().Format("2006-01-02")
	stats := map[string]int64{
		"duolingo": 0,
		"coddy":    0,
		"kavita":   0,
		"epizoden": 0,
		"edclub":   0,
	}

	row := db.QueryRow("SELECT duolingo_ms, coddy_ms, kavita_ms, epizoden_ms, edclub_ms FROM daily_stats WHERE date = ?", today)
	var duolingo, coddy, kavita, epizoden, edclub int64
	err := row.Scan(&duolingo, &coddy, &kavita, &epizoden, &edclub)
	if err == sql.ErrNoRows {
		return stats, nil
	} else if err != nil {
		return nil, err
	}

	stats["duolingo"] = duolingo
	stats["coddy"] = coddy
	stats["kavita"] = kavita
	stats["epizoden"] = epizoden
	stats["edclub"] = edclub

	return stats, nil
}

func GetTodayUnlockCode() (string, error) {
	today := time.Now().Format("2006-01-02")
	var code string
	err := db.QueryRow("SELECT code FROM unlock_codes WHERE date = ?", today).Scan(&code)
	if err == sql.ErrNoRows {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return code, nil
}

func GenerateUnlockCode() (string, error) {
	today := time.Now().Format("2006-01-02")

	// Verificar si ya existe
	existing, err := GetTodayUnlockCode()
	if err == nil && existing != "" {
		return existing, nil
	}

	// Generar código aleatorio de 6 dígitos
	r := randomGenerator()
	code := fmt.Sprintf("%06d", r.Intn(900000)+100000)

	_, err = db.Exec("INSERT OR REPLACE INTO unlock_codes (date, code) VALUES (?, ?)", today, code)
	if err != nil {
		return "", err
	}

	fmt.Printf("👁️ Código de desbloqueo generado para hoy: %s\n", code)
	return code, nil
}

func DeleteUnlockCode() error {
	today := time.Now().Format("2006-01-02")
	_, err := db.Exec("DELETE FROM unlock_codes WHERE date = ?", today)
	if err == nil {
		fmt.Println("👁️ Código de desbloqueo eliminado para hoy.")
	}
	return err
}

func LogDistraction(domain string, timeMs int64) error {
	today := time.Now().Format("2006-01-02")

	// Insertar o actualizar duracion
	_, err := db.Exec(`
		INSERT INTO distraction_logs (date, domain, duration_ms) 
		VALUES (?, ?, ?) 
		ON CONFLICT(date, domain) 
		DO UPDATE SET duration_ms = duration_ms + ?`,
		today, domain, timeMs, timeMs)

	if err != nil {
		return err
	}
	return nil
}

func GetTodayDistractions() (map[string]int64, error) {
	today := time.Now().Format("2006-01-02")
	distractions := make(map[string]int64)

	rows, err := db.Query("SELECT domain, duration_ms FROM distraction_logs WHERE date = ?", today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var domain string
		var durationMs int64
		if err := rows.Scan(&domain, &durationMs); err != nil {
			return nil, err
		}
		distractions[domain] = durationMs
	}

	return distractions, nil
}

func randomGenerator() *rand.Rand {
	s := rand.NewSource(time.Now().UnixNano())
	return rand.New(s)
}
