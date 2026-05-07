import sqlite3
import json
from http.server import BaseHTTPRequestHandler, HTTPServer
import time
from datetime import datetime
import os
import threading
import subprocess
import socket

DB_FILE = "xana_records.db"
PORT = 9998

# Cuotas en milisegundos (1 hora = 3,600,000 ms)
QUOTA_MS = 3600000 

def init_db():
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    c.execute('''
        CREATE TABLE IF NOT EXISTS daily_stats (
            date TEXT PRIMARY KEY,
            duolingo_ms INTEGER DEFAULT 0,
            coddy_ms INTEGER DEFAULT 0,
            kavita_ms INTEGER DEFAULT 0,
            epizoden_ms INTEGER DEFAULT 0,
            edclub_ms INTEGER DEFAULT 0
        )
    ''')
    c.execute('''
        CREATE TABLE IF NOT EXISTS unlock_codes (
            date TEXT PRIMARY KEY,
            code TEXT NOT NULL,
            generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )
    ''')
    conn.commit()
    conn.close()

def mark_obsidian_task(task_name):
    # Mapeo de nombres de tareas a palabras clave de búsqueda
    task_keywords = {
        "duolingo": "Duolingo",
        "coddy": "Coddy", 
        "kavita": "Kavita",
        "epizoden": "Epizoden",
        "edclub": "Edclub"
    }
    keyword = task_keywords.get(task_name)
    if not keyword:
        return
    
    # Nombres de días y meses en español
    days_es = ["Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"]
    months_es = ["Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
                 "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"]
    
    now = datetime.now()
    day_of_month = now.day
    day_name_es = days_es[now.weekday()]
    month_name_es = months_es[now.month - 1]
    year = now.year
    
    # Ruta del archivo de tareas del mes actual
    obsidian_path = "/home/overader/Documentos/Obsidian/miBoveda"
    tasks_dir = os.path.join(obsidian_path, "Tareas")
    
    # Buscar archivo del mes actual (ej. Marzo_2026.md)
    target_file = None
    for fname in os.listdir(tasks_dir):
        if fname.endswith(".md") and month_name_es in fname and str(year) in fname:
            target_file = os.path.join(tasks_dir, fname)
            break
    
    # Si no se encuentra, usar el más reciente o crear uno nuevo
    if not target_file:
        # Crear nombre de archivo
        target_file = os.path.join(tasks_dir, f"{month_name_es}_{year}.md")
        # Crear contenido inicial
        with open(target_file, "w", encoding="utf-8") as f:
            f.write(f"# Tareas - {month_name_es} {year}\n\n")
            f.write(f"## Semana {now.isocalendar()[1]} ({day_of_month} de {month_name_es})\n")
    
    # Leer el archivo
    with open(target_file, "r", encoding="utf-8") as f:
        lines = f.readlines()
    
    # Buscar encabezado del día actual (### DíaSemana Número)
    day_header_pattern = f"### {day_name_es} {day_of_month}"
    day_section_start = -1
    for i, line in enumerate(lines):
        if line.strip().startswith(day_header_pattern):
            day_section_start = i
            break
    
    # Si no existe la sección del día, crearla al final del archivo
    if day_section_start == -1:
        # Añadir nuevo encabezado de día al final
        lines.append(f"\n### {day_name_es} {day_of_month}\n")
        day_section_start = len(lines) - 1
        # Añadir tarea completada inmediatamente después
        lines.append(f"- [x] {keyword} (1 hora)\n")
        with open(target_file, "w", encoding="utf-8") as f:
            f.writelines(lines)
        print(f"👁️ Sección de día creada y tarea {task_name} marcada en {target_file}")
        return
    
    # Sección del día existe: buscar tarea dentro de esta sección
    # Determinar fin de la sección (hasta próximo encabezado ### o ## o #)
    day_section_end = len(lines)
    for i in range(day_section_start + 1, len(lines)):
        if lines[i].strip().startswith("###") or lines[i].strip().startswith("##") or lines[i].strip().startswith("#"):
            day_section_end = i
            break
    
    # Buscar línea con la palabra clave en la sección
    task_found = False
    for i in range(day_section_start + 1, day_section_end):
        if keyword.lower() in lines[i].lower() and "- [" in lines[i]:
            # Marcar como completada
            lines[i] = lines[i].replace("- [ ]", "- [x]")
            task_found = True
            break
    
    # Si no se encontró la tarea, añadirla al final de la sección
    if not task_found:
        # Insertar después del último elemento de la sección
        insert_pos = day_section_end
        lines.insert(insert_pos, f"- [x] {keyword} (1 hora)\n")
    
    # Escribir archivo
    with open(target_file, "w", encoding="utf-8") as f:
        f.writelines(lines)
    
    print(f"👁️ Tarea {task_name} marcada en {target_file}")

def update_stats(platform, time_ms):
    today = datetime.now().strftime("%Y-%m-%d")
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    
    c.execute(f"SELECT {platform}_ms FROM daily_stats WHERE date = ?", (today,))
    row = c.fetchone()
    prev_ms = row[0] if row else 0
    
    c.execute("INSERT OR IGNORE INTO daily_stats (date) VALUES (?)", (today,))
    if platform in ["duolingo", "coddy", "kavita", "epizoden", "edclub"]:
        c.execute(f"UPDATE daily_stats SET {platform}_ms = {platform}_ms + ? WHERE date = ?", (time_ms, today))
        
    new_ms = prev_ms + time_ms
    if prev_ms < QUOTA_MS and new_ms >= QUOTA_MS:
        mark_obsidian_task(platform)
        print(f"👁️ Tarea {platform} completada en Obsidian.")
        
    conn.commit()
    conn.close()
    print(f"[{datetime.now().strftime('%H:%M:%S')}] Recibidos {time_ms} ms para {platform}")

def get_today_stats():
    today = datetime.now().strftime("%Y-%m-%d")
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    c.execute("SELECT duolingo_ms, coddy_ms, kavita_ms, epizoden_ms, edclub_ms FROM daily_stats WHERE date = ?", (today,))
    row = c.fetchone()
    conn.close()
    if row:
        return {"duolingo": row[0], "coddy": row[1], "kavita": row[2], "epizoden": row[3], "edclub": row[4]}
    return {"duolingo": 0, "coddy": 0, "kavita": 0, "epizoden": 0, "edclub": 0}

def generate_unlock_code():
    """Genera un código de desbloqueo de 6 dígitos y lo guarda para hoy."""
    import random
    today = datetime.now().strftime("%Y-%m-%d")
    
    # Verificar si ya existe un código
    existing_code = get_today_unlock_code()
    if existing_code:
        print(f"👁️ Código de desbloqueo ya existe para hoy: {existing_code}")
        return existing_code
    
    # Generar nuevo código
    code = str(random.randint(100000, 999999))
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    c.execute("INSERT OR REPLACE INTO unlock_codes (date, code) VALUES (?, ?)", (today, code))
    conn.commit()
    conn.close()
    print(f"👁️ Código de desbloqueo generado para hoy: {code}")
    return code

def get_today_unlock_code():
    """Obtiene el código de desbloqueo de hoy, si existe."""
    today = datetime.now().strftime("%Y-%m-%d")
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    c.execute("SELECT code FROM unlock_codes WHERE date = ?", (today,))
    row = c.fetchone()
    conn.close()
    return row[0] if row else None

def delete_unlock_code():
    """Elimina el código de desbloqueo de hoy."""
    today = datetime.now().strftime("%Y-%m-%d")
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    c.execute("DELETE FROM unlock_codes WHERE date = ?", (today,))
    conn.commit()
    conn.close()
    print(f"👁️ Código de desbloqueo eliminado para hoy.")

def apply_total_lockdown():
    """Ejecuta el bloqueo por lista de aplicaciones (no todo el internet)."""
    print("👁️ Ejecutando CASTIGO: Bloqueando aplicaciones no productivas.")
    subprocess.run(["sudo", "/home/overader/Proyectos/XANA/daemon/app_lockdown.sh"])

def remove_total_lockdown():
    """Elimina el bloqueo por aplicaciones."""
    print("👁️ Ejecutando PERDÓN: Restaurando aplicaciones.")
    subprocess.run(["sudo", "/home/overader/Proyectos/XANA/daemon/app_unlock.sh"])

def update_block_list(urls):
    """Actualiza la lista dinámica de bloqueo con URLs no productivas."""
    # Lista blanca de páginas de estudio
    study_sites = [
        "duolingo.com",
        "coddy.tech",
        "epizoden.com",
        "edclub.com",
        "typingclub.com",
        "localhost:5002",
        "127.0.0.1:5002"
    ]
    
    # Filtrar URLs que no son de estudio
    blocked_urls = []
    for url in urls:
        url_lower = url.lower()
        is_study_site = False
        for site in study_sites:
            if site in url_lower:
                is_study_site = True
                break
        
        if not is_study_site and url_lower:
            # Extraer dominio principal
            import re
            domain_match = re.search(r'(?:https?://)?(?:www\.)?([^/\?:]+)', url_lower)
            if domain_match:
                domain = domain_match.group(1)
                if domain not in blocked_urls:
                    blocked_urls.append(domain)
    
    # Escribir lista de bloqueo
    block_list_file = "/tmp/xana_block_list.txt"
    with open(block_list_file, "w") as f:
        f.write("# Lista dinámica de bloqueo generada por X.A.N.A.\n")
        f.write("# Actualizado: " + datetime.now().strftime("%Y-%m-%d %H:%M:%S") + "\n\n")
        for domain in blocked_urls:
            f.write(f"{domain}\n")
    
    print(f"👁️ Lista de bloqueo actualizada con {len(blocked_urls)} dominios no productivos.")
    return blocked_urls

def apply_lockdown():
    # Solo bloquear si no está ya bloqueado
    if subprocess.run(["grep", "-q", "XANA LOCKDOWN", "/etc/hosts"]).returncode != 0:
        print("👁️ Ejecutando CASTIGO: Bloqueando acceso a distracciones.")
        subprocess.run(["sudo", "/home/overader/Proyectos/XANA/daemon/lockdown.sh"])

def remove_lockdown():
    # Solo desbloquear si está bloqueado
    if subprocess.run(["grep", "-q", "XANA LOCKDOWN", "/etc/hosts"]).returncode == 0:
        print("👁️ Ejecutando PERDÓN: Restaurando acceso a internet.")
        subprocess.run(["sudo", "/home/overader/Proyectos/XANA/daemon/unlock.sh"])

def enforcer_loop():
    while True:
        now = datetime.now()
        stats = get_today_stats()
        
        done_count = 0
        if stats.get('duolingo', 0) >= QUOTA_MS: done_count += 1
        if stats.get('coddy', 0) >= QUOTA_MS: done_count += 1
        if stats.get('kavita', 0) >= QUOTA_MS: done_count += 1
        if stats.get('epizoden', 0) >= QUOTA_MS: done_count += 1
        if stats.get('edclub', 0) >= QUOTA_MS: done_count += 1
        
        all_done = done_count >= 3 # Completar 3 horas (1 hora en 3 de 5 páginas)
        any_done = done_count >= 1
        
        should_lock = False
        
        # Regla 1: A partir de las 12:00 PM (mediodía) hasta las 15:59, debe haber al menos 1 tarea de 1 hora completada
        if now.hour >= 12 and now.hour < 16:
            if not any_done:
                should_lock = True
                
        # Regla 2: A partir de las 16:00 (4 PM), debe haber completado TRES tareas (3 horas)
        if now.hour >= 16:
            if not all_done:
                should_lock = True
                
        if should_lock:
            apply_total_lockdown()
            # SI ESTAMOS EN BLOQUEO: ELIMINAR CUALQUIER CÓDIGO DE DESBLOQUEO EXISTENTE
            # Esto previene que códigos de horas anteriores sirvan para desbloquear requisitos mayores
            delete_unlock_code()
        else:
            remove_total_lockdown()
            # Generar código de desbloqueo SOLO si se cumplen los requisitos ACTUALES
            
            # Verificar requisitos actuales basados en la hora
            now = datetime.now()
            required_done = 1 if now.hour >= 12 and now.hour < 16 else 3 if now.hour >= 16 else 0
            
            # Contar tareas completadas
            done_count = 0
            if stats.get('duolingo', 0) >= QUOTA_MS: done_count += 1
            if stats.get('coddy', 0) >= QUOTA_MS: done_count += 1
            if stats.get('kavita', 0) >= QUOTA_MS: done_count += 1
            if stats.get('epizoden', 0) >= QUOTA_MS: done_count += 1
            if stats.get('edclub', 0) >= QUOTA_MS: done_count += 1
            
            # Solo generar código si se cumplen los requisitos ACTUALES
            if done_count >= required_done and required_done > 0:
                if get_today_unlock_code() is None:
                    generate_unlock_code()
            else:
                # Si no cumple requisitos actuales, eliminar código existente
                delete_unlock_code()
        
        # Apagado obligatorio a las 23:00 (11:00 PM) para evitar desvelos
        if now.hour == 23 and now.minute <= 2:
            print("👁️ Ejecutando APAGADO: Hora de dormir. Ordenando poweroff.")
            subprocess.run(["systemctl", "poweroff"])
        
        # Revisar cada 1 minuto
        time.sleep(60)

class XanaRequestHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == '/':
            self.send_response(200)
            self.send_header('Content-Type', 'text/html; charset=utf-8')
            self.end_headers()
            
            stats = get_today_stats()
            
            def format_ms(ms):
                mins = ms // 60000
                return f"{mins} min"
                
            html = f"""
            <html>
            <head>
                <title>Panel de Humillación - X.A.N.A.</title>
                <style>
                    body {{ font-family: monospace; background-color: #111; color: #0f0; padding: 40px; text-align: center; }}
                    h1 {{ color: #f00; font-size: 3em; margin-bottom: 5px; }}
                    .subtitle {{ color: #888; margin-bottom: 40px; }}
                    .card-container {{ display: flex; justify-content: center; gap: 20px; flex-wrap: wrap; }}
                    .card {{ border: 2px solid #333; border-radius: 10px; padding: 20px; width: 250px; background: #222; }}
                    .done {{ color: #0f0; font-weight: bold; font-size: 1.5em; text-shadow: 0 0 5px #0f0; }}
                    .pending {{ color: #f90; font-size: 1.5em; }}
                    .rules {{ margin-top: 50px; border-top: 1px dashed #555; padding-top: 20px; color: #aaa; text-align: left; max-width: 600px; margin-left: auto; margin-right: auto; }}
                </style>
            </head>
            <body>
                <h1>👁️ X.A.N.A.</h1>
                <div class="subtitle">Panel de Humillación de OverAder</div>
                
                <div class="card-container">
                    <div class="card">
                        <h2>Duolingo</h2>
                        <p id="duolingo-stats" class="{'done' if stats['duolingo'] >= QUOTA_MS else 'pending'}">{format_ms(stats['duolingo'])} / 60 min</p>
                    </div>
                    <div class="card">
                        <h2>Coddy</h2>
                        <p id="coddy-stats" class="{'done' if stats['coddy'] >= QUOTA_MS else 'pending'}">{format_ms(stats['coddy'])} / 60 min</p>
                    </div>
                    <div class="card">
                        <h2>Kavita</h2>
                        <p id="kavita-stats" class="{'done' if stats['kavita'] >= QUOTA_MS else 'pending'}">{format_ms(stats['kavita'])} / 60 min</p>
                    </div>
                    <div class="card">
                        <h2>Epizoden</h2>
                        <p id="epizoden-stats" class="{'done' if stats['epizoden'] >= QUOTA_MS else 'pending'}">{format_ms(stats['epizoden'])} / 60 min</p>
                    </div>
                    <div class="card">
                        <h2>Edclub</h2>
                        <p id="edclub-stats" class="{'done' if stats['edclub'] >= QUOTA_MS else 'pending'}">{format_ms(stats['edclub'])} / 60 min</p>
                    </div>
                </div>
                
                <div class="rules">
                    <h3>Protocolos de Castigo:</h3>
                    <ul>
                        <li><b>12:00 PM:</b> Corte de internet si no hay al menos UNA tarea completa (60 min).</li>
                        <li><b>16:00 PM:</b> Corte de internet total si no están completadas 3 horas (en 3 de las 5 plataformas).</li>
                        <li><b>23:00 PM:</b> Apagado inmediato del sistema. Ve a dormir.</li>
                    </ul>
                </div>

                <div id="unlock-section" style="margin-top: 40px; border: 2px solid #333; border-radius: 10px; padding: 20px; background: #222; max-width: 600px; margin-left: auto; margin-right: auto; display: none;">
                    <h3 style="color: #0af;">Código de Desbloqueo</h3>
                    <p id="unlock-code-placeholder" style="font-size: 2em; font-weight: bold; color: #ff0; text-shadow: 0 0 10px #ff0;">--- ---</p>
                    <p style="color: #aaa; font-size: 0.9em;">Este código aparece cuando cumples tus cuotas. Es tu trofeo de productividad.</p>
                </div>

                <script>
                    function updateStats() {{
                        fetch('/api/stats')
                            .then(response => response.json())
                            .then(data => {{
                                updateCard('duolingo', data.duolingo);
                                updateCard('coddy', data.coddy);
                                updateCard('kavita', data.kavita);
                                updateCard('epizoden', data.epizoden);
                                updateCard('edclub', data.edclub);
                                
                                let doneCount = 0;
                                if(data.duolingo >= 3600000) doneCount++;
                                if(data.coddy >= 3600000) doneCount++;
                                if(data.kavita >= 3600000) doneCount++;
                                if(data.epizoden >= 3600000) doneCount++;
                                if(data.edclub >= 3600000) doneCount++;
                                
                                const msgEl = document.getElementById('success-msg');
                                if(doneCount >= 3) {{
                                    if(!msgEl) {{
                                        const msg = document.createElement('h2');
                                        msg.id = 'success-msg';
                                        msg.style.color = '#0f0';
                                        msg.style.textShadow = '0 0 10px #0f0';
                                        msg.style.marginTop = '30px';
                                        msg.textContent = '¡Misión Completa! Estás libre de las cadenas (por hoy).';
                                        document.querySelector('.subtitle').insertAdjacentElement('afterend', msg);
                                    }}
                                }} else {{
                                    if(msgEl) msgEl.remove();
                                }}
                                updateUnlockCode();
                            }})
                            .catch(error => console.error('Error actualizando stats:', error));
                    }}
                    
                    function updateCard(platform, ms) {{
                        const element = document.getElementById(platform + '-stats');
                        if (!element) return;
                        
                        const mins = Math.floor(ms / 60000);
                        const isDone = ms >= {QUOTA_MS};
                        element.textContent = `${{mins}} min / 60 min`;
                        element.className = isDone ? 'done' : 'pending';
                    }}

                    function updateUnlockCode() {{
                        fetch('/api/unlock_code')
                            .then(response => response.json())
                            .then(data => {{
                                const code = data.code;
                                const section = document.getElementById('unlock-section');
                                const placeholder = document.getElementById('unlock-code-placeholder');
                                if (code) {{
                                    section.style.display = 'block';
                                    placeholder.textContent = code;
                                }} else {{
                                    section.style.display = 'none';
                                }}
                            }})
                            .catch(error => console.error('Error obteniendo código:', error));
                    }}
                    
                    // Actualizar cada 10 segundos
                    setInterval(updateStats, 10000);
                    
                    // Actualizar inmediatamente al cargar
                    window.addEventListener('DOMContentLoaded', updateStats);
                </script>
            </body>
            </html>
            """
            self.wfile.write(html.encode('utf-8'))
        elif self.path == '/api/stats':
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.send_header('Access-Control-Allow-Origin', '*')
            self.end_headers()
            stats = get_today_stats()
            self.wfile.write(json.dumps(stats).encode('utf-8'))
        elif self.path == '/api/unlock_code':
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.send_header('Access-Control-Allow-Origin', '*')
            self.end_headers()
            code = get_today_unlock_code()
            self.wfile.write(json.dumps({"code": code}).encode('utf-8'))
        elif self.path == '/api/validate_code':
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.send_header('Access-Control-Allow-Origin', '*')
            self.end_headers()
            
            # Este endpoint es GET, devuelve el estado de validez del código actual
            code = get_today_unlock_code()
            
            # Verificar si el código es válido para los requisitos actuales
            now = datetime.now()
            stats = get_today_stats()
            
            # Contar tareas completadas
            done_count = 0
            if stats.get('duolingo', 0) >= QUOTA_MS: done_count += 1
            if stats.get('coddy', 0) >= QUOTA_MS: done_count += 1
            if stats.get('kavita', 0) >= QUOTA_MS: done_count += 1
            if stats.get('epizoden', 0) >= QUOTA_MS: done_count += 1
            if stats.get('edclub', 0) >= QUOTA_MS: done_count += 1
            
            # Requisitos actuales
            required_done = 1 if now.hour >= 12 and now.hour < 16 else 3 if now.hour >= 16 else 0
            
            is_valid = code is not None and done_count >= required_done and required_done > 0
            
            self.wfile.write(json.dumps({
                "code_exists": code is not None,
                "code": code,
                "is_valid": is_valid,
                "done_count": done_count,
                "required_count": required_done,
                "current_hour": now.hour,
                "message": "Código válido" if is_valid else "Código no válido para requisitos actuales"
            }).encode('utf-8'))
        else:
            self.send_response(404)
            self.end_headers()

    def do_POST(self):
        if self.path == '/api/report':
            content_length = int(self.headers['Content-Length'])
            post_data = self.rfile.read(content_length)
            try:
                data = json.loads(post_data.decode('utf-8'))
                reports = data.get('reports', {})
                for platform, time_ms in reports.items():
                    if time_ms > 0:
                        update_stats(platform, time_ms)
                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.send_header('Access-Control-Allow-Origin', '*')
                self.end_headers()
                self.wfile.write(json.dumps({"status": "ok"}).encode('utf-8'))
            except json.JSONDecodeError:
                self.send_response(400)
                self.end_headers()
        elif self.path == '/api/update_tabs':
            content_length = int(self.headers['Content-Length'])
            post_data = self.rfile.read(content_length)
            try:
                data = json.loads(post_data.decode('utf-8'))
                urls = data.get('urls', [])
                blocked = update_block_list(urls)
                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.send_header('Access-Control-Allow-Origin', '*')
                self.end_headers()
                self.wfile.write(json.dumps({
                    "status": "ok",
                    "blocked_count": len(blocked),
                    "blocked": blocked
                }).encode('utf-8'))
            except Exception as e:
                print(f"Error procesando pestañas: {e}")
                self.send_response(500)
                self.end_headers()
        elif self.path == '/api/check_code':
            content_length = int(self.headers['Content-Length'])
            post_data = self.rfile.read(content_length)
            try:
                data = json.loads(post_data.decode('utf-8'))
                user_code = data.get('code', '')
                
                # Obtener código actual
                current_code = get_today_unlock_code()
                
                # Verificar si el código es válido para los requisitos actuales
                now = datetime.now()
                stats = get_today_stats()
                
                # Contar tareas completadas
                done_count = 0
                if stats.get('duolingo', 0) >= QUOTA_MS: done_count += 1
                if stats.get('coddy', 0) >= QUOTA_MS: done_count += 1
                if stats.get('kavita', 0) >= QUOTA_MS: done_count += 1
                if stats.get('epizoden', 0) >= QUOTA_MS: done_count += 1
                if stats.get('edclub', 0) >= QUOTA_MS: done_count += 1
                
                # Requisitos actuales
                required_done = 1 if now.hour >= 12 and now.hour < 16 else 3 if now.hour >= 16 else 0
                
                # Verificar código
                code_matches = current_code is not None and user_code == current_code
                meets_requirements = done_count >= required_done and required_done > 0
                is_valid = code_matches and meets_requirements
                
                # Si el código es válido, desbloquear
                if is_valid:
                    remove_total_lockdown()
                    print(f"👁️ Código válido ingresado: {user_code}. Sistema desbloqueado.")
                
                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.send_header('Access-Control-Allow-Origin', '*')
                self.end_headers()
                self.wfile.write(json.dumps({
                    "code_matches": code_matches,
                    "meets_requirements": meets_requirements,
                    "is_valid": is_valid,
                    "done_count": done_count,
                    "required_count": required_done,
                    "current_hour": now.hour,
                    "message": "Código válido. Sistema desbloqueado." if is_valid else "Código inválido o no cumple requisitos."
                }).encode('utf-8'))
                
            except Exception as e:
                print(f"Error verificando código: {e}")
                self.send_response(500)
                self.end_headers()
        else:
            self.send_response(404)
            self.end_headers()
            
    def do_OPTIONS(self):
        self.send_response(200)
        self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Access-Control-Allow-Methods', 'POST, OPTIONS')
        self.send_header('Access-Control-Allow-Headers', 'Content-Type')
        self.end_headers()

def run(server_class=HTTPServer, handler_class=XanaRequestHandler, port=PORT):
    init_db()
    
    enforcer_thread = threading.Thread(target=enforcer_loop, daemon=True)
    enforcer_thread.start()
    
    server_address = ('127.0.0.1', port)
    # Create a custom server class with SO_REUSEADDR
    class ReuseAddrServer(server_class):
        def server_bind(self):
            self.socket.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            super().server_bind()
    
    httpd = ReuseAddrServer(server_address, handler_class)
    print(f"👁️ X.A.N.A. Daemon iniciado en el puerto {port}...")
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        pass
    httpd.server_close()

if __name__ == '__main__':
    run()
