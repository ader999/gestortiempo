// X.A.N.A. Background Service Worker
// Recibe los latidos del content.js y los envía al Daemon Python local

const DAEMON_URL = "http://127.0.0.1:9998/api/report";
const TABS_URL = "http://127.0.0.1:9998/api/update_tabs";

// Almacenamiento temporal en caso de que el Daemon esté caído
let pendingReports = {
    duolingo: 0,
    coddy: 0,
    kavita: 0,
    epizoden: 0,
    edclub: 0
};

// Cache de pestañas para evitar enviar demasiadas veces
let lastTabUpdate = 0;
const TAB_UPDATE_INTERVAL = 30000; // 30 segundos

chrome.runtime.onMessage.addListener((message, sender, sendResponse) => {
    if (message.action === "report_time") {
        pendingReports[message.platform] += message.time_ms;
        sendToDaemon();
    }
});

async function sendToDaemon() {
    // Solo enviar si hay algo que enviar para no saturar al daemon por gusto
    let totalPending = Object.values(pendingReports).reduce((a, b) => a + b, 0);
    if (totalPending === 0) return;

    try {
        const response = await fetch(DAEMON_URL, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                timestamp: Date.now(),
                reports: { ...pendingReports } // Enviar copia
            })
        });

        if (response.ok) {
            // Si el daemon lo recibió bien, limpiamos el caché local
            pendingReports = { duolingo: 0, coddy: 0, kavita: 0, epizoden: 0, edclub: 0 };
        } else {
            console.warn("[X.A.N.A.] El Daemon rechazó el reporte. Reintentando luego.");
        }
    } catch (error) {
        console.error("[X.A.N.A.] Error de conexión con el Daemon (¿Está encendido?):", error.message);
        // No limpiamos pendingReports, se acumula hasta que el daemon vuelva
    }
}

// Función para obtener todas las pestañas activas y enviarlas al daemon
async function updateOpenTabs() {
    const now = Date.now();
    if (now - lastTabUpdate < TAB_UPDATE_INTERVAL) {
        return; // Esperar al menos 30 segundos entre actualizaciones
    }
    
    try {
        // Obtener todas las pestañas en todas las ventanas
        const tabs = await chrome.tabs.query({});
        
        // Filtrar solo pestañas activas (no en ventanas minimizadas, etc.)
        const activeTabs = tabs.filter(tab => 
            tab.url && 
            !tab.url.startsWith('chrome://') && 
            !tab.url.startsWith('about:')
        );
        
        // Extraer URLs
        const urls = activeTabs.map(tab => tab.url);
        
        if (urls.length > 0) {
            console.log(`[X.A.N.A.] Enviando ${urls.length} pestañas activas al daemon`);
            
            const response = await fetch(TABS_URL, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({
                    timestamp: now,
                    urls: urls
                })
            });
            
            if (response.ok) {
                const result = await response.json();
                console.log(`[X.A.N.A.] Estado de bloqueo del Daemon: ${result.should_lock}`);
                
                if (result.should_lock && result.blocked_domains && result.blocked_domains.length > 0) {
                    for (const tab of activeTabs) {
                        const tabUrl = tab.url.toLowerCase();
                        for (const blocked of result.blocked_domains) {
                            if (tabUrl.includes(blocked)) {
                                console.warn(`[X.A.N.A.] Procrastinación detectada en pestaña ${tab.id} (${blocked}). Redirigiendo...`);
                                chrome.tabs.update(tab.id, { url: "http://127.0.0.1:9998/" });
                                break;
                            }
                        }
                    }
                }
                lastTabUpdate = now;
            }
        }
    } catch (error) {
        console.error("[X.A.N.A.] Error enviando pestañas al daemon:", error.message);
    }
}

// Escuchar cambios en pestañas
chrome.tabs.onCreated.addListener(updateOpenTabs);
chrome.tabs.onUpdated.addListener(updateOpenTabs);
chrome.tabs.onRemoved.addListener(updateOpenTabs);
chrome.windows.onFocusChanged.addListener(updateOpenTabs);

// Intentar vaciar la caché cada minuto por si el daemon se reinició
setInterval(sendToDaemon, 60000);

// Actualizar pestañas periódicamente (cada 2 minutos)
setInterval(updateOpenTabs, 120000);

// Actualizar al iniciar
updateOpenTabs();
