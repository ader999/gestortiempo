#!/bin/bash
# X.A.N.A. Lockdown Script - Ejecutor de Castigos
# Debe correr con sudo

# Si ya está bloqueado, no hacer nada
if grep -q "XANA LOCKDOWN" /etc/hosts; then
    exit 0
fi

echo "Iniciando protocolo de bloqueo X.A.N.A..."

# Hacer backup por si acaso
cp /etc/hosts /etc/hosts.xana.bak

# Añadir lista negra de distracciones
cat <<EOF >> /etc/hosts
# --- XANA LOCKDOWN START ---
127.0.0.1 youtube.com www.youtube.com
127.0.0.1 reddit.com www.reddit.com
127.0.0.1 twitter.com x.com www.twitter.com
127.0.0.1 facebook.com www.facebook.com
127.0.0.1 instagram.com www.instagram.com
127.0.0.1 tiktok.com www.tiktok.com
127.0.0.1 netflix.com www.netflix.com
127.0.0.1 twitch.tv www.twitch.tv
127.0.0.1 discord.com www.discord.com
127.0.0.1 whatsapp.com web.whatsapp.com
127.0.0.1 cuevana3.ch cuevana.biz www.cuevana3.ch www.cuevana.biz
127.0.0.1 animeflv.net www.animeflv.net
127.0.0.1 jkanime.net www.jkanime.net
127.0.0.1 crunchyroll.com www.crunchyroll.com
# --- XANA LOCKDOWN END ---
EOF

# Limpiar caché de DNS local (común en Pop!_OS / Ubuntu)
systemctl restart systemd-resolved || true

echo "Bloqueo aplicado. Productividad obligatoria activada."
