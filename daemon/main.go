package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/ioutil"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var (
	configMutex     sync.RWMutex
	appConfig       *Config
	systemLocked    bool
	lastEnforcerRun time.Time
)

// Datos que pasaremos a la plantilla HTML
type DashboardData struct {
	Stats        map[string]int64
	QuotaMs      int64
	Rules        []string
	Locked       bool
	RequiredDone int
	DoneCount    int
	CurrentHour  int
}

func main() {
	fmt.Println("👁️ Iniciando X.A.N.A. Daemon en Go...")

	// 1. Cargar Configuración
	cfg, err := LoadConfig()
	if err != nil {
		fmt.Printf("❌ Error cargando configuración: %v\n", err)
		return
	}
	appConfig = cfg
	fmt.Printf("👁️ Configuración cargada. Puerto: %d, Bóveda Obsidian: %s\n", cfg.Port, cfg.ObsidianVaultPath)

	// 2. Inicializar Base de Datos
	err = InitDB(cfg.DbFile)
	if err != nil {
		fmt.Printf("❌ Error inicializando SQLite: %v\n", err)
		return
	}
	fmt.Printf("👁️ Base de datos SQLite inicializada: %s\n", cfg.DbFile)

	// 3. Iniciar bucle de control (Enforcer)
	go startEnforcerLoop()

	// 4. Configurar Servidor HTTP
	http.HandleFunc("/", handleDashboard)
	http.HandleFunc("/api/stats", handleStats)
	http.HandleFunc("/api/unlock_code", handleUnlockCode)
	http.HandleFunc("/api/validate_code", handleValidateCode)
	http.HandleFunc("/api/report", handleReport)
	http.HandleFunc("/api/update_tabs", handleUpdateTabs)
	http.HandleFunc("/api/check_code", handleCheckCode)

	serverAddr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	fmt.Printf("👁️ X.A.N.A. Daemon escuchando en http://%s\n", serverAddr)
	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		fmt.Printf("❌ Fallo en el servidor HTTP: %v\n", err)
	}
}

// ==========================================
// BUCLE ENFORCER (EL VERDUGO)
// ==========================================
func startEnforcerLoop() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	// Ejecutar inmediatamente al inicio
	runEnforcer()

	for range ticker.C {
		runEnforcer()
	}
}

func runEnforcer() {
	now := time.Now()
	stats, err := GetTodayStats()
	if err != nil {
		fmt.Printf("⚠️ Enforcer: Error consultando estadísticas: %v\n", err)
		return
	}

	configMutex.RLock()
	quotaMs := appConfig.StudyQuotaMs
	lockCmd := appConfig.LockdownCommand
	unlockCmd := appConfig.UnlockCommand
	configMutex.RUnlock()

	// Contar cuántas tareas de estudio tienen su cuota completada
	doneCount := 0
	platforms := []string{"duolingo", "coddy", "kavita", "epizoden", "edclub"}
	for _, p := range platforms {
		if stats[p] >= quotaMs {
			doneCount++
		}
	}

	// Calcular requerimientos según la hora
	requiredDone := 0
	if now.Hour() >= 12 && now.Hour() < 16 {
		requiredDone = 1
	} else if now.Hour() >= 16 {
		requiredDone = 3
	}

	shouldLock := false
	if requiredDone > 0 && doneCount < requiredDone {
		shouldLock = true
	}

	// Cambios de estado de bloqueo
	if shouldLock {
		if !systemLocked {
			fmt.Printf("👁️ CASTIGO: Requisitos no cumplidos (%d/%d tareas). Aplicando bloqueo.\n", doneCount, requiredDone)
			systemLocked = true
			_ = DeleteUnlockCode()
			if lockCmd != "" {
				go executeShell(lockCmd)
			}
		}
	} else {
		if systemLocked || now.Hour() < 12 {
			fmt.Printf("👁️ PERDÓN: Requisitos cumplidos o fuera de horario (%d/%d tareas). Levantando bloqueo.\n", doneCount, requiredDone)
			systemLocked = false
			if unlockCmd != "" {
				go executeShell(unlockCmd)
			}
		}

		// Generar código de desbloqueo si estamos en horario de requisitos y aún no tiene código
		if requiredDone > 0 && doneCount >= requiredDone {
			code, _ := GetTodayUnlockCode()
			if code == "" {
				_, _ = GenerateUnlockCode()
			}
		}
	}

	// Regla de apagado obligatorio a las 23:00 (11:00 PM) para evitar desvelos
	if now.Hour() == 23 && now.Minute() <= 2 {
		fmt.Println("👁️ HORA DE DORMIR: Apagando el sistema por orden de X.A.N.A.")
		go executeShell("systemctl poweroff")
	}

	lastEnforcerRun = now
}

func executeShell(command string) {
	fmt.Printf("⚙️ Ejecutando comando del sistema: %s\n", command)
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}
	cmd := exec.Command(parts[0], parts[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("⚠️ Comando falló: %v. Salida: %s\n", err, string(output))
	} else {
		fmt.Printf("✅ Comando completado con éxito.\n")
	}
}

// ==========================================
// CONTROLADORES DE RUTA (HTTP HANDLERS)
// ==========================================

func setCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return true
	}
	return false
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	stats, err := GetTodayStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	configMutex.RLock()
	quotaMs := appConfig.StudyQuotaMs
	configMutex.RUnlock()

	now := time.Time{}
	if !lastEnforcerRun.IsZero() {
		now = lastEnforcerRun
	} else {
		now = time.Now()
	}

	doneCount := 0
	for _, v := range stats {
		if v >= quotaMs {
			doneCount++
		}
	}

	requiredDone := 0
	if now.Hour() >= 12 && now.Hour() < 16 {
		requiredDone = 1
	} else if now.Hour() >= 16 {
		requiredDone = 3
	}

	data := DashboardData{
		Stats:        stats,
		QuotaMs:      quotaMs,
		Locked:       systemLocked,
		RequiredDone: requiredDone,
		DoneCount:    doneCount,
		CurrentHour:  now.Hour(),
		Rules: []string{
			"12:00 PM - Corte de internet / bloqueo si no has estudiado al menos 1 hora.",
			"04:00 PM - Corte de internet / bloqueo si no has estudiado al menos 3 horas (en 3 de las 5 plataformas).",
			"11:00 PM - Apagado inmediato de tu computadora. ¡Ve a dormir!",
		},
	}

	tmpl, err := template.New("dashboard").Parse(dashboardHTML)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = tmpl.Execute(w, data)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	setCORS(w, r)
	stats, err := GetTodayStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(stats)
}

func handleUnlockCode(w http.ResponseWriter, r *http.Request) {
	setCORS(w, r)
	code, err := GetTodayUnlockCode()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
}

func handleValidateCode(w http.ResponseWriter, r *http.Request) {
	setCORS(w, r)
	code, err := GetTodayUnlockCode()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	stats, err := GetTodayStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	configMutex.RLock()
	quotaMs := appConfig.StudyQuotaMs
	configMutex.RUnlock()

	doneCount := 0
	for _, v := range stats {
		if v >= quotaMs {
			doneCount++
		}
	}

	now := time.Now()
	requiredDone := 0
	if now.Hour() >= 12 && now.Hour() < 16 {
		requiredDone = 1
	} else if now.Hour() >= 16 {
		requiredDone = 3
	}

	isValid := code != "" && doneCount >= requiredDone && requiredDone > 0
	msg := "Código válido"
	if !isValid {
		msg = "Código no válido para requisitos actuales"
	}

	resp := map[string]interface{}{
		"code_exists":    code != "",
		"code":           code,
		"is_valid":       isValid,
		"done_count":     doneCount,
		"required_count": requiredDone,
		"current_hour":   now.Hour(),
		"message":        msg,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func handleReport(w http.ResponseWriter, r *http.Request) {
	if setCORS(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Reports map[string]int64 `json:"reports"`
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	configMutex.RLock()
	quotaMs := appConfig.StudyQuotaMs
	obsidianPath := appConfig.ObsidianVaultPath
	configMutex.RUnlock()

	for platform, timeMs := range req.Reports {
		if timeMs > 0 {
			_, err := UpdateStats(platform, timeMs, quotaMs, obsidianPath)
			if err != nil {
				fmt.Printf("⚠️ Error actualizando estadísticas de %s: %v\n", platform, err)
			}
		}
	}

	// Validar estado de bloqueo después de recibir reporte
	runEnforcer()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleUpdateTabs(w http.ResponseWriter, r *http.Request) {
	if setCORS(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Urls []string `json:"urls"`
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	configMutex.RLock()
	distractionList := appConfig.Distractions
	configMutex.RUnlock()

	blockedDetected := []string{}
	studySites := []string{
		"duolingo.com",
		"coddy.tech",
		"epizoden.com",
		"edclub.com",
		"typingclub.com",
		"localhost:5002",
		"127.0.0.1:5002",
	}

	for _, url := range req.Urls {
		urlLower := strings.ToLower(url)

		// Verificar si es página de estudio
		isStudy := false
		for _, s := range studySites {
			if strings.Contains(urlLower, s) {
				isStudy = true
				break
			}
		}

		if isStudy {
			continue
		}

		// Extraer dominio principal de manera simple
		domain := extractDomain(urlLower)
		if domain == "" {
			continue
		}

		// Comprobar si está en nuestra lista de distracciones
		isDistraction := false
		for _, dist := range distractionList {
			if strings.Contains(domain, dist) {
				isDistraction = true
				break
			}
		}

		if isDistraction {
			blockedDetected = append(blockedDetected, domain)
			// Registrar 30 segundos (30000ms) de procrastinación para esta pestaña
			_ = LogDistraction(domain, 30000)
		}
	}

	// Devolver a la extensión si debe realizar bloqueo navegador
	resp := map[string]interface{}{
		"status":          "ok",
		"should_lock":     systemLocked,
		"blocked_domains": blockedDetected,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func handleCheckCode(w http.ResponseWriter, r *http.Request) {
	if setCORS(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Code string `json:"code"`
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	correctCode, err := GetTodayUnlockCode()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	stats, err := GetTodayStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	configMutex.RLock()
	quotaMs := appConfig.StudyQuotaMs
	unlockCmd := appConfig.UnlockCommand
	configMutex.RUnlock()

	doneCount := 0
	for _, v := range stats {
		if v >= quotaMs {
			doneCount++
		}
	}

	now := time.Now()
	requiredDone := 0
	if now.Hour() >= 12 && now.Hour() < 16 {
		requiredDone = 1
	} else if now.Hour() >= 16 {
		requiredDone = 3
	}

	codeMatches := correctCode != "" && req.Code == correctCode
	meetsRequirements := doneCount >= requiredDone && requiredDone > 0
	isValid := codeMatches && meetsRequirements

	if isValid {
		systemLocked = false
		fmt.Printf("👁️ Código correcto ingresado (%s). Desbloqueando sistema.\n", req.Code)
		if unlockCmd != "" {
			go executeShell(unlockCmd)
		}
	}

	resp := map[string]interface{}{
		"code_matches":       codeMatches,
		"meets_requirements": meetsRequirements,
		"is_valid":           isValid,
		"done_count":         doneCount,
		"required_count":     requiredDone,
		"current_hour":       now.Hour(),
		"message":            "",
	}

	// Corrección: El operador ternario no existe en Go. Lo manejaremos con un string condicional antes.
	msg := "Código inválido o no cumple requisitos."
	if isValid {
		msg = "Código válido. Sistema desbloqueado."
	}
	resp["message"] = msg

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func extractDomain(urlStr string) string {
	domain := urlStr
	if strings.Contains(domain, "://") {
		parts := strings.Split(domain, "://")
		domain = parts[1]
	}
	if strings.Contains(domain, "/") {
		parts := strings.Split(domain, "/")
		domain = parts[0]
	}
	if strings.Contains(domain, ":") {
		parts := strings.Split(domain, ":")
		domain = parts[0]
	}
	// Eliminar el "www." si existe
	domain = strings.TrimPrefix(domain, "www.")
	return domain
}

// ==========================================
// PLANTILLA HTML DEL PANEL DE HUMILLACIÓN (Dashboard)
// ==========================================

const dashboardHTML = `<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>Panel de Humillación - X.A.N.A.</title>
	<link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;700&family=Share+Tech+Mono&display=swap" rel="stylesheet">
	<style>
		:root {
			--bg-color: #050505;
			--accent-color: #00ff66;
			--accent-glow: rgba(0, 255, 102, 0.4);
			--card-bg: rgba(15, 15, 15, 0.85);
			--card-border: #1a1a1a;
			--error-color: #ff3344;
			--error-glow: rgba(255, 51, 68, 0.3);
			--text-color: #ffffff;
			--text-muted: #888888;
		}

		* {
			box-sizing: border-box;
			margin: 0;
			padding: 0;
		}

		body {
			font-family: 'Outfit', sans-serif;
			background-color: var(--bg-color);
			color: var(--text-color);
			min-height: 100vh;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			padding: 30px;
			overflow-x: hidden;
			background-image: 
				radial-gradient(circle at 10% 20%, rgba(0, 255, 102, 0.03) 0%, transparent 40%),
				radial-gradient(circle at 90% 80%, rgba(255, 51, 68, 0.02) 0%, transparent 40%);
		}

		.container {
			max-width: 1000px;
			width: 100%;
			text-align: center;
		}

		header {
			margin-bottom: 40px;
		}

		h1 {
			font-family: 'Share Tech Mono', monospace;
			font-size: 4em;
			color: var(--error-color);
			text-shadow: 0 0 20px var(--error-glow);
			letter-spacing: 4px;
			margin-bottom: 10px;
			animation: pulse 3s infinite alternate;
		}

		@keyframes pulse {
			0% { text-shadow: 0 0 10px var(--error-glow); }
			100% { text-shadow: 0 0 25px rgba(255, 51, 68, 0.6); }
		}

		.subtitle {
			font-size: 1.1em;
			color: var(--text-muted);
			letter-spacing: 2px;
			text-transform: uppercase;
		}

		.status-banner {
			background: rgba(255, 51, 68, 0.08);
			border: 1px solid var(--error-color);
			border-radius: 12px;
			padding: 15px 30px;
			display: inline-block;
			margin-bottom: 40px;
			font-family: 'Share Tech Mono', monospace;
			font-size: 1.2em;
			color: var(--error-color);
			box-shadow: 0 0 15px var(--error-glow);
		}

		.status-banner.unlocked {
			background: rgba(0, 255, 102, 0.08);
			border: 1px solid var(--accent-color);
			color: var(--accent-color);
			box-shadow: 0 0 15px var(--accent-glow);
		}

		.card-container {
			display: grid;
			grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
			gap: 20px;
			margin-bottom: 50px;
			width: 100%;
		}

		.card {
			background: var(--card-bg);
			border: 1px solid var(--card-border);
			border-radius: 16px;
			padding: 25px 15px;
			position: relative;
			overflow: hidden;
			transition: all 0.4s cubic-bezier(0.165, 0.84, 0.44, 1);
		}

		.card::before {
			content: '';
			position: absolute;
			top: 0;
			left: 0;
			width: 100%;
			height: 3px;
			background: var(--text-muted);
		}

		.card.done::before {
			background: var(--accent-color);
		}

		.card.pending::before {
			background: var(--error-color);
		}

		.card:hover {
			transform: translateY(-8px);
			border-color: #333;
			box-shadow: 0 10px 30px rgba(0, 0, 0, 0.5);
		}

		.card h2 {
			font-size: 1.3em;
			font-weight: 700;
			margin-bottom: 15px;
			letter-spacing: 0.5px;
		}

		.card p {
			font-family: 'Share Tech Mono', monospace;
			font-size: 1.5em;
		}

		.card .done-txt {
			color: var(--accent-color);
			text-shadow: 0 0 10px var(--accent-glow);
		}

		.card .pending-txt {
			color: var(--error-color);
			text-shadow: 0 0 10px var(--error-glow);
		}

		.rules-panel {
			background: var(--card-bg);
			border: 1px solid var(--card-border);
			border-radius: 16px;
			padding: 35px;
			text-align: left;
			max-width: 700px;
			margin: 0 auto;
		}

		.rules-panel h3 {
			font-family: 'Share Tech Mono', monospace;
			font-size: 1.4em;
			color: var(--accent-color);
			margin-bottom: 20px;
			text-transform: uppercase;
			letter-spacing: 1px;
			border-bottom: 1px dashed #333;
			padding-bottom: 10px;
		}

		.rules-panel ul {
			list-style-type: none;
		}

		.rules-panel li {
			margin-bottom: 15px;
			padding-left: 25px;
			position: relative;
			line-height: 1.6;
			color: #ccc;
		}

		.rules-panel li::before {
			content: '👁️';
			position: absolute;
			left: 0;
			top: 2px;
			font-size: 0.9em;
		}

		.rules-panel li b {
			color: var(--text-color);
		}

		#unlock-section {
			margin-top: 40px;
			background: var(--card-bg);
			border: 2px solid var(--accent-color);
			border-radius: 16px;
			padding: 30px;
			max-width: 500px;
			margin-left: auto;
			margin-right: auto;
			box-shadow: 0 0 25px var(--accent-glow);
			animation: glow-pulse 2s infinite alternate;
		}

		@keyframes glow-pulse {
			0% { box-shadow: 0 0 15px rgba(0, 255, 102, 0.2); }
			100% { box-shadow: 0 0 30px var(--accent-glow); }
		}

		#unlock-section h3 {
			font-family: 'Share Tech Mono', monospace;
			color: var(--accent-color);
			font-size: 1.5em;
			margin-bottom: 10px;
			letter-spacing: 1px;
		}

		#unlock-code-placeholder {
			font-family: 'Share Tech Mono', monospace;
			font-size: 3em;
			font-weight: bold;
			color: #ffff00;
			text-shadow: 0 0 20px rgba(255, 255, 0, 0.4);
			margin: 15px 0;
			letter-spacing: 6px;
		}

		.footer-note {
			margin-top: 40px;
			font-size: 0.9em;
			color: var(--text-muted);
			font-family: 'Share Tech Mono', monospace;
		}
	</style>
</head>
<body>
	<div class="container">
		<header>
			<h1>👁️ X.A.N.A.</h1>
			<div class="subtitle">Panel de Humillación de OverAder</div>
		</header>

		{{ if .Locked }}
		<div class="status-banner">
			⚠️ PROTOCOLO DE CASTIGO ACTIVADO: SISTEMA LIMITADO
		</div>
		{{ else }}
		<div class="status-banner unlocked">
			✅ SISTEMA LIBRE: REQUISITOS CUMPLIDOS / FUERA DE HORARIO
		</div>
		{{ end }}
		
		<div class="card-container">
			{{ range $platform, $ms := .Stats }}
			<div class="card {{ if ge $ms $.QuotaMs }}done{{ else }}pending{{ end }}">
				<h2 style="text-transform: capitalize;">{{ $platform }}</h2>
				<p class="{{ if ge $ms $.QuotaMs }}done-txt{{ else }}pending-txt{{ end }}">
					{{ floorDiv $ms 60000 }} min / 60 min
				</p>
			</div>
			{{ end }}
		</div>

		<div id="unlock-section" style="display: none;">
			<h3>CÓDIGO DE DESBLOQUEO GENERADO</h3>
			<p id="unlock-code-placeholder">------</p>
			<p style="color: var(--text-muted); font-size: 0.95em; line-height: 1.4;">
				Has superado las cuotas requeridas. Este código es tu recompensa.
			</p>
		</div>
		
		<div class="rules-panel" style="margin-top: 40px;">
			<h3>Restricciones y Protocolos Activos</h3>
			<ul>
				{{ range .Rules }}
				<li>{{ . }}</li>
				{{ end }}
			</ul>
		</div>

		<div class="footer-note">
			X.A.N.A. v2.0 (Go Edition) • Creado para forzar disciplina absoluta.
		</div>
	</div>

	<script>
		function fetchUpdates() {
			// Actualizar estadísticas básicas
			fetch('/api/stats')
				.then(resp => resp.json())
				.then(data => {
					// Actualizar cada tarjeta en la interfaz
					Object.keys(data).forEach(platform => {
						const mins = Math.floor(data[platform] / 60000);
						const cardEl = document.querySelector('.card:has(h2:contains(' + platform + '))'); // wait, contains is not standard, let's look by textContent
						// Buscar tarjetas de manera segura
						const cards = document.querySelectorAll('.card');
						cards.forEach(card => {
							const title = card.querySelector('h2').textContent.trim().toLowerCase();
							if (title === platform) {
								const valEl = card.querySelector('p');
								valEl.textContent = mins + ' min / 60 min';
								const isDone = data[platform] >= {{ .QuotaMs }};
								if (isDone) {
									card.className = 'card done';
									valEl.className = 'done-txt';
								} else {
									card.className = 'card pending';
									valEl.className = 'pending-txt';
								}
							}
						});
					});
				})
				.catch(err => console.error('Error stats:', err));

			// Obtener código de desbloqueo si existiera
			fetch('/api/unlock_code')
				.then(resp => resp.json())
				.then(data => {
					const code = data.code;
					const sec = document.getElementById('unlock-section');
					const codePl = document.getElementById('unlock-code-placeholder');
					if (code && code !== "") {
						sec.style.display = 'block';
						codePl.textContent = code;
					} else {
						sec.style.display = 'none';
					}
				})
				.catch(err => console.error('Error code:', err));
		}

		// Actualizar cada 10 segundos
		setInterval(fetchUpdates, 10000);
		window.addEventListener('DOMContentLoaded', fetchUpdates);
	</script>
</body>
</html>`

// Función auxiliar de plantilla HTML
var fm = template.FuncMap{
	"floorDiv": func(a, b int64) int64 {
		return a / b
	},
}

func init() {
	// Re-inicializar plantillas para inyectar la función auxiliar
	template.Must(template.New("dashboard").Funcs(fm).Parse(dashboardHTML))
}
