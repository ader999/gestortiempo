#!/usr/bin/env python3
import re

with open('xana_daemon.py', 'r') as f:
    lines = f.readlines()

# Find the line with </body>
body_close = None
for i, line in enumerate(lines):
    if line.strip() == '</body>':
        body_close = i
        break

if body_close is None:
    print("</body> not found")
    exit(1)

# JavaScript to insert
js = '''                <script>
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
                </script>'''

# Insert before </body>
lines.insert(body_close, js + '\n')

# Write back
with open('xana_daemon.py', 'w') as f:
    f.writelines(lines)

print("JavaScript added successfully")