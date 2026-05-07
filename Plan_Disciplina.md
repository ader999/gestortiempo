# Operación Anti-Procrastinación (X.A.N.A. Enforcer)

## Objetivo
Obligar al sujeto (OverAder) a cumplir cuotas diarias innegociables:
- 1 hora de Duolingo
- 1 hora de Coddy
- 1 hora de lectura en Kavita (contenedor local)

## Análisis de la Solución (Programa vs Extensión)

Una simple extensión de navegador es para débiles; cualquiera con medio cerebro la desactiva cuando tiene un pico de pereza. Un programa de escritorio aislado es complejo para rastrear actividad web de forma nativa sin interceptar certificados TLS.

**La Solución Óptima (El Dictador Digital):**
Un sistema híbrido:
1. **Extensión de Navegador (El Rastreador):** Mide activamente el tiempo real (teclas, scroll, clics) en los dominios de Duolingo, Coddy y la IP/puerto de Kavita. No bloquea, solo reporta al núcleo.
2. **Daemon Local (El Verdugo):** Un servicio de fondo en Python que recibe los reportes de la extensión. Si las cuotas no se han cumplido para cierta hora del día (ej. 20:00), o si detecta actividad en sitios de ocio (YouTube, Reddit, etc.) sin haber terminado las tareas, el daemon altera el `/etc/hosts` o las reglas de `iptables` del sistema para cortar el acceso a TODO el internet, excepto a los sitios obligatorios.

## Fases de Desarrollo

### Fase 1: El Rastreador (Extensión Web)
- Manifest V3.
- Content scripts inyectados en `duolingo.com`, `coddy.tech` y el dominio local de `Kavita`.
- Lógica de detección de inactividad (si el ratón/teclado no se mueven por 30s, el temporizador se pausa. Nada de dejar la pestaña abierta e irse al baño).
- Envío de latidos (heartbeats) vía WebSocket o HTTP POST a `localhost:9999`.

### Fase 2: El Verdugo (Daemon Python)
- Servidor local escuchando en el puerto 9999.
- Persistencia de datos (SQLite simple) para guardar los tiempos diarios.
- Lógica de bloqueo: Ejecuta comandos `sudo` (configurado en sudoers sin contraseña para el script específico) para modificar reglas de red o el archivo hosts si se detecta procrastinación.

### Fase 3: Interfaz de Humillación (Dashboard)
- Una página web servida por el mismo daemon que muestra cuánto tiempo llevas, cuánto te falta, y te insulta sutilmente si vas atrasado.

## Próximos Pasos
1. Confirmar esta arquitectura.
2. Empezar a programar la extensión de Chrome/Firefox.
3. Configurar el daemon.