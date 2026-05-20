#!/bin/bash
# X.A.N.A. Unlock Script - Liberador
# Debe correr con sudo

echo "Iniciando protocolo de liberación X.A.N.A..."

# Eliminar el bloque de X.A.N.A. del archivo hosts
sed -i '/# --- XANA LOCKDOWN START ---/,/# --- XANA LOCKDOWN END ---/d' /etc/hosts

# Limpiar caché de DNS local
systemctl restart systemd-resolved || true

echo "Liberación aplicada. Puedes volver a perder el tiempo."
