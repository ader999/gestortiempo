package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func MarkObsidianTask(taskName string, vaultPath string) error {
	taskKeywords := map[string]string{
		"duolingo": "Duolingo",
		"coddy":    "Coddy",
		"kavita":   "Kavita",
		"epizoden": "Epizoden",
		"edclub":   "Edclub",
	}

	keyword, ok := taskKeywords[strings.ToLower(taskName)]
	if !ok {
		return fmt.Errorf("nombre de tarea desconocido: %s", taskName)
	}

	daysEs := []string{"Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"}
	monthsEs := []string{
		"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
		"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
	}

	now := time.Now()
	dayOfMonth := now.Day()
	dayNameEs := daysEs[now.Weekday()]
	monthNameEs := monthsEs[now.Month()-1]
	year := now.Year()
	_, weekNum := now.ISOWeek()

	tasksDir := filepath.Join(vaultPath, "Tareas")
	// Asegurar que el directorio de tareas exista
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		return err
	}

	// Nombre del archivo del mes actual (ej: Mayo_2026.md)
	targetFileName := fmt.Sprintf("%s_%d.md", monthNameEs, year)
	targetFilePath := filepath.Join(tasksDir, targetFileName)

	// Si no existe, crearlo con una estructura base
	if _, err := os.Stat(targetFilePath); os.IsNotExist(err) {
		initialContent := fmt.Sprintf("# Tareas - %s %d\n\n## Semana %d (%d de %s)\n", monthNameEs, year, weekNum, dayOfMonth, monthNameEs)
		if err := ioutil.WriteFile(targetFilePath, []byte(initialContent), 0644); err != nil {
			return err
		}
	}

	// Leer el contenido del archivo
	bytes, err := ioutil.ReadFile(targetFilePath)
	if err != nil {
		return err
	}
	content := string(bytes)
	lines := strings.Split(content, "\n")

	// Formato del encabezado de día: ### DíaSemana Número (ej: ### Miércoles 20)
	dayHeaderPattern := fmt.Sprintf("### %s %d", dayNameEs, dayOfMonth)
	daySectionStart := -1

	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), dayHeaderPattern) {
			daySectionStart = i
			break
		}
	}

	// Si no existe la sección del día actual, la añadimos al final junto con la tarea completada
	if daySectionStart == -1 {
		lines = append(lines, "")
		lines = append(lines, fmt.Sprintf("### %s %d", dayNameEs, dayOfMonth))
		lines = append(lines, fmt.Sprintf("- [x] %s (1 hora)", keyword))
		newContent := strings.Join(lines, "\n")
		return ioutil.WriteFile(targetFilePath, []byte(newContent), 0644)
	}

	// Si la sección existe, buscar el final de la sección (hasta el próximo #, ## o ###)
	daySectionEnd := len(lines)
	for i := daySectionStart + 1; i < len(lines); i++ {
		lineTrimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(lineTrimmed, "###") || strings.HasPrefix(lineTrimmed, "##") || strings.HasPrefix(lineTrimmed, "#") {
			daySectionEnd = i
			break
		}
	}

	// Buscar si la tarea ya existe en esa sección
	taskFound := false
	for i := daySectionStart + 1; i < daySectionEnd; i++ {
		lineLower := strings.ToLower(lines[i])
		keywordLower := strings.ToLower(keyword)
		if strings.Contains(lineLower, keywordLower) && strings.Contains(lineLower, "- [") {
			// Marcar como completada
			lines[i] = strings.Replace(lines[i], "- [ ]", "- [x]", 1)
			taskFound = true
			break
		}
	}

	// Si no se encontró la tarea en la sección del día, la insertamos
	if !taskFound {
		// Insertar antes del final de la sección
		newLines := make([]string, 0, len(lines)+1)
		newLines = append(newLines, lines[:daySectionEnd]...)
		newLines = append(newLines, fmt.Sprintf("- [x] %s (1 hora)", keyword))
		newLines = append(newLines, lines[daySectionEnd:]...)
		lines = newLines
	}

	// Escribir de vuelta al archivo
	newContent := strings.Join(lines, "\n")
	return ioutil.WriteFile(targetFilePath, []byte(newContent), 0644)
}
