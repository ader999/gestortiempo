# Modificaciones al Sistema X.A.N.A.

## Cambios Realizados

### 1. **Reemplazo del Bloqueo Total de Internet**
- **ANTES**: `internet_lockdown.sh` bloqueaba TODO el tráfico de red usando iptables
- **AHORA**: `app_lockdown.sh` bloquea solo aplicaciones específicas y dominios no productivos
- **VENTAJA**: Internet sigue funcionando, solo se bloquean distracciones específicas

### 2. **Nuevo Sistema de Bloqueo por Aplicaciones**
- **Scripts nuevos**:
  - `app_lockdown.sh` - Bloquea aplicaciones de la lista y dominios dinámicos
  - `app_unlock.sh` - Restaura aplicaciones bloqueadas
- **Métodos de bloqueo**:
  1. Termina procesos de aplicaciones no productivas
  2. Usa cgroups para limitar nuevas instancias
  3. Bloquea dominios específicos con iptables

### 3. **Rastreo Dinámico de Pestañas**
- **Extensión modificada**: Ahora rastrea todas las pestañas abiertas
- **API nueva**: `/api/update_tabs` recibe URLs y actualiza lista de bloqueo
- **Lista blanca**: Páginas de estudio siempre permitidas:
  - duolingo.com, coddy.tech, epizoden.com, edclub.com, typingclub.com
  - localhost:5002 (Kavita), 127.0.0.1:5002

### 4. **Modificaciones al Daemon**
- **Funciones cambiadas**:
  - `apply_total_lockdown()` ahora usa `app_lockdown.sh`
  - `remove_total_lockdown()` ahora usa `app_unlock.sh`
- **Funciones nuevas**:
  - `update_block_list(urls)` - Filtra URLs y crea lista de bloqueo dinámica
- **Endpoint nuevo**: `/api/update_tabs` para recibir pestañas de la extensión

### 5. **Modificaciones a la Extensión**
- **background.js**: Agrega rastreo de pestañas y envío al daemon
- **manifest.json**: Agrega permiso `"tabs"` para acceder a pestañas
- **Funcionalidad**: Cada 30 segundos envía pestañas activas al daemon

## Archivos Modificados

### Modificados:
1. `/daemon/xana_daemon.py` - Daemon principal
2. `/extension/background.js` - Service worker de extensión
3. `/extension/manifest.json` - Manifest de extensión

### Nuevos:
1. `/daemon/app_lockdown.sh` - Script de bloqueo por aplicaciones
2. `/daemon/app_unlock.sh` - Script de desbloqueo
3. `/test_modifications.py` - Script de prueba
4. `CAMBIOS_MODIFICACIONES.md` - Este documento

### Backup:
1. `/daemon/xana_daemon.py.backup` - Copia del daemon original

## Cómo Funciona Ahora

### Flujo de Bloqueo:
1. **Usuario no cumple cuotas** → Daemon detecta castigo
2. **Daemon ejecuta** `app_lockdown.sh` (no `internet_lockdown.sh`)
3. **Script bloquea**:
   - Aplicaciones: firefox, chrome, discord, steam, etc.
   - Dominios: youtube.com, reddit.com, etc. (lista base)
   - Dominios dinámicos: de pestañas abiertas no productivas
4. **Páginas de estudio** SIEMPRE permitidas

### Flujo de Pestañas:
1. **Extensión detecta** pestañas nuevas/cambios
2. **Envía URLs** al daemon via `/api/update_tabs`
3. **Daemon filtra** URLs, mantiene estudio, bloquea distracciones
4. **Actualiza** `/tmp/xana_block_list.txt` con dominios a bloquear
5. **Script de bloqueo** aplica reglas iptables para esos dominios

## Ventajas del Nuevo Sistema

1. **Internet funcional**: No se corta toda la conexión
2. **Bloqueo inteligente**: Solo lo que realmente distrae
3. **Dinámico**: Se adapta a lo que el usuario está viendo
4. **Estudio garantizado**: Páginas educativas siempre accesibles
5. **Menos disruptivo**: No afecta otras tareas legítimas

## Instrucciones de Uso

### 1. Recargar Extensión:
```bash
# Navegar a chrome://extensions/
# Activar "Modo desarrollador"
# Recargar extensión X.A.N.A.
```

### 2. Reiniciar Daemon:
```bash
cd /home/overader/Proyectos/XANA/daemon
pkill -f xana_daemon.py  # Si está ejecutándose
python3 xana_daemon.py
```

### 3. Probar Modificaciones:
```bash
cd /home/overader/Proyectos/XANA
python3 test_modifications.py
```

### 4. Bloqueo Manual (para pruebas):
```bash
sudo /home/overader/Proyectos/XANA/daemon/app_lockdown.sh
sudo /home/overader/Proyectos/XANA/daemon/app_unlock.sh
```

## Notas Técnicas

### Lista Blanca de Estudio:
```python
study_sites = [
    "duolingo.com",
    "coddy.tech", 
    "epizoden.com",
    "edclub.com",
    "typingclub.com",
    "localhost:5002",
    "127.0.0.1:5002"
]
```

### Archivo de Lista Dinámica:
- Ubicación: `/tmp/xana_block_list.txt`
- Formato: Un dominio por línea
- Ejemplo:
  ```
  # Lista dinámica de bloqueo generada por X.A.N.A.
  # Actualizado: 2026-04-20 16:30:00
  
  youtube.com
  reddit.com
  twitter.com
  ```

### Permisos Requeridos:
- **sudo**: Para scripts de bloqueo/desbloqueo
- **tabs**: Para extensión (ya agregado)
- **iptables**: Para bloqueo de red (opcional, fallback disponible)

## Solución de Problemas

### Si el bloqueo no funciona:
1. Verificar que el daemon esté ejecutándose
2. Verificar permisos de ejecución: `chmod +x *.sh`
3. Verificar iptables: `sudo iptables -L -n`
4. Revisar logs del daemon

### Si la extensión no envía pestañas:
1. Verificar permisos en manifest.json
2. Revisar consola de extensión (chrome://extensions/)
3. Verificar conexión al daemon: `curl http://127.0.0.1:9998/api/stats`

### Restaurar sistema original:
```bash
cp /home/overader/Proyectos/XANA/daemon/xana_daemon.py.backup \
   /home/overader/Proyectos/XANA/daemon/xana_daemon.py
```

## Conclusión

El sistema ahora es más inteligente y menos disruptivo:
- **NO** bloquea todo el internet
- **SÍ** bloquea aplicaciones y sitios específicos
- **SÍ** se adapta a lo que el usuario está viendo
- **SÍ** garantiza acceso a herramientas de estudio

La filosofía cambia de "castigo total" a "bloqueo quirúrgico". 👁️