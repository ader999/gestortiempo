// X.A.N.A. Content Script - El Rastreador Inflexible

let isActive = false;
let lastActivityTime = Date.now();
let activeTimeAccumulator = 0; // en milisegundos

const REPORT_INTERVAL = 10000; // Reportar cada 10 segundos al background script

// Detectar qué plataforma estamos vigilando

let currentPlatform = "unknown";
let inactivityThreshold = 30000; // 30 segundos por defecto

if (window.location.hostname.includes("duolingo.com")) {
    currentPlatform = "duolingo";
} else if (window.location.hostname.includes("coddy.tech")) {
    currentPlatform = "coddy";
} else if (window.location.hostname.includes("epizoden.com")) {
    currentPlatform = "epizoden";
    inactivityThreshold = 450000; // 7.5 minutos para epizoden
} else if (window.location.hostname.includes("edclub.com") || window.location.hostname.includes("typingclub.com")) {
    currentPlatform = "edclub";
} else if ((window.location.hostname === "localhost" || window.location.hostname === "127.0.0.1") && window.location.port === "5002") {
    currentPlatform = "kavita";
}


// Función para registrar actividad
function resetActivityTimer() {
    if (!isActive) {
        console.log(`[X.A.N.A.] Actividad detectada en ${currentPlatform}. Empezando a contar.`);
    }
    isActive = true;
    lastActivityTime = Date.now();
}

// Escuchar eventos reales del usuario (nada de simulaciones baratas)
const eventsToTrack = ['mousemove', 'mousedown', 'keydown', 'scroll', 'touchstart'];
eventsToTrack.forEach(eventType => {
    document.addEventListener(eventType, resetActivityTimer, { passive: true });
});

// Bucle principal de verificación y reporte
setInterval(() => {
    const now = Date.now();
    
    // Si han pasado más de inactivityThreshold ms desde la última acción, el usuario está perdiendo el tiempo
    if (now - lastActivityTime > inactivityThreshold) {
        if (isActive) {
            console.log(`[X.A.N.A.] Usuario inactivo en ${currentPlatform}. Pausando contador.`);
            isActive = false;
        }
    } else {
        // Solo contar tiempo si la pestaña está visible
        if (document.visibilityState === 'visible') {
            // Está activo en el último intervalo
            activeTimeAccumulator += REPORT_INTERVAL;
            
            // Enviar el tiempo acumulado al background script para que lo mande al Daemon
            chrome.runtime.sendMessage({
                action: "report_time",
                platform: currentPlatform,
                time_ms: REPORT_INTERVAL
            });
        }
    }
}, REPORT_INTERVAL);

console.log(`[X.A.N.A.] Rastreador inyectado con éxito en ${currentPlatform}. No intentes hacer trampas.`);
