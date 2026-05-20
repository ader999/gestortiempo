#!/usr/bin/env python3
import re
import sys

with open('xana_daemon.py', 'r') as f:
    content = f.read()

# Find the HTML block pattern
# We'll replace from "html = f\"\"\"" to the closing triple quotes
# Use a more precise pattern
pattern = r'(\s+html = f""".*?"""\n\s+self\.wfile\.write\(html\.encode\(\'utf-8\'\)\))'
match = re.search(pattern, content, re.DOTALL)
if not match:
    print("Could not find HTML block")
    sys.exit(1)

old_block = match.group(1)
print(f"Old block length: {len(old_block)}")

# New HTML block with JavaScript
new_html = '''            html = f"""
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
                </div>
                
                <div class="rules">
                    <h3>Protocolos de Castigo:</h3>
                    <ul>
                        <li><b>12:00 PM:</b> Corte de internet si no hay al menos UNA tarea completa (60 min).</li>
                        <li><b>19:00 PM:</b> Corte de internet total si no están LAS TRES completadas.</li>
                        <li><b>23:00 PM:</b> Apagado inmediato del sistema. Ve a dormir.</li>
                    </ul>
                </div>
                
                <script>
                    function updateStats() {{
                        fetch('/api/stats')
                            .then(response => response.json())
                            .then(data => {{
                                updateCard('duolingo', data.duolingo);
                                updateCard('coddy', data.coddy);
                                updateCard('kavita', data.kavita);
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
                    
                    // Actualizar cada 10 segundos
                    setInterval(updateStats, 10000);
                    
                    // Actualizar inmediatamente al cargar
                    window.addEventListener('DOMContentLoaded', updateStats);
                </script>
            </body>
            </html>
            """
            self.wfile.write(html.encode('utf-8'))'''

# Replace
new_content = content.replace(old_block, new_html)

# Write backup
import shutil
shutil.copy2('xana_daemon.py', 'xana_daemon.py.backup')

# Write new version
with open('xana_daemon.py', 'w') as f:
    f.write(new_content)

print("Daemon updated successfully")