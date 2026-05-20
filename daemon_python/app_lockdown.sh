#!/bin/bash
# X.A.N.A. Application Lockdown - Bloqueo por lista de aplicaciones
# Debe correr con sudo
# Bloquea aplicaciones específicas en lugar de todo el internet

set -e

echo "👁️ Iniciando BLOQUEO por lista de aplicaciones - X.A.N.A."

# Lista de aplicaciones a bloquear (se puede modificar dinámicamente)
# Formato: "nombre_proceso" o "comando_completo"
APPS_TO_BLOCK=(
    # Navegadores
    "firefox"
    "chrome"
    "chromium"
    "brave"
    # Redes sociales
    "discord"
    "telegram-desktop"
    # Juegos
    "steam"
    "lutris"
    # Streaming
    "vlc"
    "mpv"
)

# Archivo donde se guarda la lista dinámica de aplicaciones bloqueadas
BLOCK_LIST_FILE="/tmp/xana_block_list.txt"

# Si existe un archivo con lista dinámica, cargarla
if [ -f "$BLOCK_LIST_FILE" ]; then
    echo "Cargando lista dinámica de bloqueo desde $BLOCK_LIST_FILE"
    # Leer la lista, ignorando líneas vacías y comentarios
    while IFS= read -r line || [ -n "$line" ]; do
        line_clean=$(echo "$line" | sed 's/#.*//' | xargs)
        if [ -n "$line_clean" ]; then
            APPS_TO_BLOCK+=("$line_clean")
        fi
    done < "$BLOCK_LIST_FILE"
fi

echo "Aplicaciones a bloquear:"
printf "  - %s\n" "${APPS_TO_BLOCK[@]}"

# Método 1: Usar pkill para terminar procesos (más agresivo)
echo ""
echo "Terminando procesos de aplicaciones bloqueadas..."
for app in "${APPS_TO_BLOCK[@]}"; do
    # Intentar terminar procesos suavemente primero
    pkill -f "$app" 2>/dev/null || true
    # Si sigue activo después de 2 segundos, forzar terminación
    sleep 0.1
    if pgrep -f "$app" >/dev/null 2>&1; then
        echo "  Forzando terminación de $app..."
        pkill -9 -f "$app" 2>/dev/null || true
    fi
done

# Método 2: Usar cgroups para limitar nuevas instancias (Linux)
if command -v cgcreate &> /dev/null; then
    echo ""
    echo "Configurando cgroups para prevenir nuevas instancias..."
    
    # Crear cgroup para bloqueo
    cgcreate -g cpu,memory:/xana-block 2>/dev/null || true
    
    # Limitar CPU a 0% (prácticamente inutilizable)
    echo "0" > /sys/fs/cgroup/cpu/xana-block/cpu.shares 2>/dev/null || true
    
    # Limitar memoria a 1MB (insuficiente para ejecutar)
    echo "1M" > /sys/fs/cgroup/memory/xana-block/memory.limit_in_bytes 2>/dev/null || true
    
    # Mover procesos existentes al cgroup
    for app in "${APPS_TO_BLOCK[@]}"; do
        pids=$(pgrep -f "$app" 2>/dev/null || true)
        for pid in $pids; do
            echo "$pid" > /sys/fs/cgroup/cpu/xana-block/cgroup.procs 2>/dev/null || true
            echo "$pid" > /sys/fs/cgroup/memory/xana-block/cgroup.procs 2>/dev/null || true
        done
    done
fi

# Método 3: Bloquear puertos específicos para aplicaciones y dominios dinámicos
echo ""
echo "Configurando reglas iptables para aplicaciones y dominios no productivos..."
if command -v iptables &> /dev/null; then
    # Bloquear puertos comunes de aplicaciones
    # Discord
    iptables -A OUTPUT -p tcp --dport 443 -d discord.com -j DROP 2>/dev/null || true
    iptables -A OUTPUT -p tcp --dport 443 -d *.discord.com -j DROP 2>/dev/null || true
    
    # Redes sociales comunes (lista base)
    for domain in youtube.com reddit.com twitter.com facebook.com instagram.com tiktok.com netflix.com twitch.tv; do
        iptables -A OUTPUT -p tcp --dport 443 -d "$domain" -j DROP 2>/dev/null || true
        iptables -A OUTPUT -p tcp --dport 443 -d "www.$domain" -j DROP 2>/dev/null || true
    done
    
    # Bloquear dominios de la lista dinámica
    if [ -f "$BLOCK_LIST_FILE" ]; then
        echo "Aplicando bloqueo de dominios dinámicos..."
        while IFS= read -r domain || [ -n "$domain" ]; do
            domain_clean=$(echo "$domain" | sed 's/#.*//' | xargs)
            if [ -n "$domain_clean" ] && [[ "$domain_clean" != "" ]]; then
                iptables -A OUTPUT -p tcp --dport 443 -d "$domain_clean" -j DROP 2>/dev/null || true
                iptables -A OUTPUT -p tcp --dport 443 -d "www.$domain_clean" -j DROP 2>/dev/null || true
                echo "  Bloqueado: $domain_clean"
            fi
        done < "$BLOCK_LIST_FILE"
    fi
    
    # PERMITIR siempre páginas de estudio
    for domain in duolingo.com coddy.tech epizoden.com edclub.com typingclub.com localhost 127.0.0.1; do
        iptables -D OUTPUT -p tcp --dport 443 -d "$domain" -j DROP 2>/dev/null || true
        iptables -A OUTPUT -p tcp --dport 443 -d "$domain" -j ACCEPT 2>/dev/null || true
    done
fi

echo ""
echo "✅ BLOQUEO POR APLICACIONES ACTIVADO"
echo "   - Aplicaciones bloqueadas: ${#APPS_TO_BLOCK[@]}"
echo "   - Procesos terminados o limitados"
echo "   - Páginas de estudio PERMITIDAS (duolingo.com, coddy.tech, epizoden.com, edclub.com, localhost:5002)"
echo "   - El Daemon X.A.N.A. sigue funcionando"
echo ""
echo "Para desbloquear ejecuta: sudo /home/overader/Proyectos/XANA/daemon/app_unlock.sh"