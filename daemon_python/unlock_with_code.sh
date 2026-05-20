#!/bin/bash
# X.A.N.A. Unlock with Code - Desbloqueo con código de 6 dígitos
# Debe correr con sudo

set -e

DB_FILE="/home/overader/Proyectos/XANA/daemon/xana_records.db"

echo "👁️ Sistema de Desbloqueo X.A.N.A."
echo ""

# Obtener fecha actual en formato YYYY-MM-DD
TODAY=$(date +%Y-%m-%d)

# Verificar si hay código para hoy
CODE=$(sqlite3 "$DB_FILE" "SELECT code FROM unlock_codes WHERE date = '$TODAY';" 2>/dev/null)

if [ -z "$CODE" ]; then
    echo "❌ No hay código de desbloqueo disponible para hoy."
    echo "   Debes completar tus cuotas primero."
    exit 1
fi

echo "✅ Hay un código de desbloqueo disponible para hoy."
echo ""

# Solicitar código al usuario
read -sp "Ingresa el código de 6 dígitos: " INPUT_CODE
echo ""

if [ "$INPUT_CODE" = "$CODE" ]; then
    echo "🎉 ¡Código correcto! Desbloqueando internet..."
    /home/overader/Proyectos/XANA/daemon/internet_unlock.sh
    echo ""
    echo "👁️ El castigo ha terminado. Eres libre (por hoy)."
else
    echo "❌ Código incorrecto. El bloqueo continúa."
    echo "   Intenta de nuevo cuando hayas cumplido tu cuota."
    exit 1
fi