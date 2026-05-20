#!/bin/bash
# X.A.N.A. Internet Full Lockdown - Bloqueo Total de Internet
# Debe correr con sudo
# ADVERTENCIA: Esto cortará TODO el tráfico de red excepto localhost.
#               Si estás conectado por SSH, perderás la conexión.

set -e

echo "👁️ Iniciando BLOQUEO TOTAL de internet - X.A.N.A."

# Método 1: iptables (preferido si está disponible)
if command -v iptables &> /dev/null; then
    echo "Usando iptables para bloquear tráfico externo..."
    
    # Guardar reglas actuales para restaurar después
    iptables-save > /etc/iptables.xana.backup 2>/dev/null || true
    
    # Política por defecto DROP en OUTPUT (tráfico saliente)
    iptables -P OUTPUT DROP
    # Permitir tráfico de loopback (localhost)
    iptables -A OUTPUT -o lo -j ACCEPT
    # Permitir conexiones establecidas y relacionadas (para mantener sesiones existentes)
    iptables -A OUTPUT -m state --state ESTABLISHED,RELATED -j ACCEPT
    # Permitir DNS (necesario para resolver nombres)
    iptables -A OUTPUT -p udp --dport 53 -j ACCEPT
    iptables -A OUTPUT -p tcp --dport 53 -j ACCEPT
    # Permitir Telegram (excepción para emergencias)
    iptables -A OUTPUT -d api.telegram.org -j ACCEPT
    iptables -A OUTPUT -d telegram.org -j ACCEPT
    iptables -A OUTPUT -d web.telegram.org -j ACCEPT
    
    # Permitir Redes Locales (por si Kavita está en la LAN)
    iptables -A OUTPUT -d 192.168.0.0/16 -j ACCEPT
    iptables -A OUTPUT -d 10.0.0.0/8 -j ACCEPT
    iptables -A OUTPUT -d 172.16.0.0/12 -j ACCEPT

    # Permitir Páginas de Estudio (intentando resolver dominio en el momento)
    for domain in duolingo.com www.duolingo.com coddy.tech www.coddy.tech epizoden.com www.epizoden.com edclub.com www.edclub.com; do
        iptables -A OUTPUT -d $domain -j ACCEPT 2>/dev/null || true
    done
    
    echo "Reglas iptables aplicadas. Todo el tráfico externo bloqueado excepto Telegram, DNS, LAN y plataformas de estudio."
    
# Método 2: nmcli (NetworkManager)
elif command -v nmcli &> /dev/null; then
    echo "Usando NetworkManager para apagar la conexión..."
    nmcli networking off
    echo "Red desactivada. Solo localhost disponible."

# Método 3: systemd-networkd
elif systemctl is-active --quiet systemd-networkd; then
    echo "Usando systemd-networkd para apagar la conexión..."
    systemctl stop systemd-networkd
    echo "Red desactivada."

else
    echo "ERROR: No se encontró método para bloquear internet."
    echo "       Se aplicará bloqueo de hosts como fallback."
    # Fallback al bloqueo de distracciones
    /home/overader/Proyectos/XANA/daemon/lockdown.sh
    exit 1
fi

echo ""
echo "✅ BLOQUEO TOTAL ACTIVADO"
echo "   - No cargará ninguna página web externa"
echo "   - Solo localhost (127.0.0.1) sigue accesible"
echo "   - Telegram permitido para emergencias (api.telegram.org, telegram.org, web.telegram.org)"
echo "   - El Daemon X.A.N.A. sigue funcionando"
echo ""
echo "Para desbloquear ejecuta: sudo /home/overader/Proyectos/XANA/daemon/unlock_with_code.sh"
echo "(Requiere código de desbloqueo que aparece al cumplir tus cuotas)"