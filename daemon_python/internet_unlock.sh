#!/bin/bash
# X.A.N.A. Internet Unlock - Restauración de Conexión Total
# Debe correr con sudo

set -e

echo "👁️ Restaurando conexión a internet - X.A.N.A."

# Método 1: iptables (restaurar reglas guardadas)
if command -v iptables &> /dev/null && [ -f /etc/iptables.xana.backup ]; then
    echo "Restaurando reglas iptables desde backup..."
    iptables-restore < /etc/iptables.xana.backup
    rm -f /etc/iptables.xana.backup
    echo "Reglas iptables restauradas."
    
# Método 2: nmcli
elif command -v nmcli &> /dev/null; then
    echo "Activando red con NetworkManager..."
    nmcli networking on
    echo "Red activada."

# Método 3: systemd-networkd
elif systemctl is-active --quiet systemd-networkd 2>/dev/null; then
    echo "Reiniciando systemd-networkd..."
    systemctl start systemd-networkd
    echo "Red activada."

else
    echo "ERROR: No se pudo restaurar la conexión automáticamente."
    echo "       Restaurando bloqueo de hosts..."
    /home/overader/Proyectos/XANA/daemon/unlock.sh
    exit 1
fi

echo ""
echo "✅ CONEXIÓN RESTAURADA"
echo "   - Internet completamente accesible"
echo "   - El castigo ha terminado (por ahora)"