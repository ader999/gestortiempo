#!/bin/bash
# X.A.N.A. Application Unlock - Restauración de aplicaciones bloqueadas
# Debe correr con sudo

set -e

echo "👁️ Restaurando aplicaciones bloqueadas - X.A.N.A."

# Limpiar cgroups si existen
if [ -d "/sys/fs/cgroup/cpu/xana-block" ]; then
    echo "Eliminando cgroups de bloqueo..."
    cgdelete -g cpu,memory:/xana-block 2>/dev/null || true
fi

# Limpiar reglas iptables específicas
if command -v iptables &> /dev/null; then
    echo "Limpiando reglas iptables de bloqueo..."
    
    # Eliminar reglas de bloqueo de Discord
    iptables -D OUTPUT -p tcp --dport 443 -d discord.com -j DROP 2>/dev/null || true
    iptables -D OUTPUT -p tcp --dport 443 -d *.discord.com -j DROP 2>/dev/null || true
    
    # Eliminar reglas de bloqueo de redes sociales
    for domain in youtube.com reddit.com twitter.com facebook.com instagram.com tiktok.com netflix.com twitch.tv; do
        iptables -D OUTPUT -p tcp --dport 443 -d "$domain" -j DROP 2>/dev/null || true
        iptables -D OUTPUT -p tcp --dport 443 -d "www.$domain" -j DROP 2>/dev/null || true
    done
    
    # Eliminar reglas de bloqueo dinámicas
    BLOCK_LIST_FILE="/tmp/xana_block_list.txt"
    if [ -f "$BLOCK_LIST_FILE" ]; then
        echo "Eliminando reglas de bloqueo dinámicas..."
        while IFS= read -r domain || [ -n "$domain" ]; do
            domain_clean=$(echo "$domain" | sed 's/#.*//' | xargs)
            if [ -n "$domain_clean" ] && [[ "$domain_clean" != "" ]]; then
                iptables -D OUTPUT -p tcp --dport 443 -d "$domain_clean" -j DROP 2>/dev/null || true
                iptables -D OUTPUT -p tcp --dport 443 -d "www.$domain_clean" -j DROP 2>/dev/null || true
            fi
        done < "$BLOCK_LIST_FILE"
    fi
    
    # Asegurarse de que las páginas de estudio sigan permitidas
    for domain in duolingo.com coddy.tech epizoden.com edclub.com typingclub.com localhost 127.0.0.1; do
        iptables -D OUTPUT -p tcp --dport 443 -d "$domain" -j DROP 2>/dev/null || true
        iptables -A OUTPUT -p tcp --dport 443 -d "$domain" -j ACCEPT 2>/dev/null || true
    done
fi

# Eliminar archivo de lista dinámica si existe
BLOCK_LIST_FILE="/tmp/xana_block_list.txt"
if [ -f "$BLOCK_LIST_FILE" ]; then
    echo "Eliminando lista dinámica de bloqueo..."
    rm -f "$BLOCK_LIST_FILE"
fi

echo ""
echo "✅ APLICACIONES RESTAURADAS"
echo "   - Todas las aplicaciones están disponibles nuevamente"
echo "   - El castigo ha terminado (por ahora)"
echo "   - Las páginas de estudio siguen accesibles"