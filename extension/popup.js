// X.A.N.A. Popup Script
const DAEMON_URL = "http://127.0.0.1:9998/api/stats";
const QUOTA_MS = 3600000; // 1 hora en milisegundos

function formatTime(ms) {
    const minutes = Math.floor(ms / 60000);
    return `${minutes} min`;
}

function updateUI(data) {
    const container = document.getElementById('stats-container');
    if (!data || typeof data !== 'object') {
        container.innerHTML = '<div class="error">Error: datos inválidos</div>';
        return;
    }
    
    const platforms = [
        { key: 'duolingo', name: 'Duolingo' },
        { key: 'coddy', name: 'Coddy' },
        { key: 'kavita', name: 'Kavita' },
        { key: 'epizoden', name: 'Epizoden' },
        { key: 'edclub', name: 'Edclub' }
    ];
    
    let html = '';
    platforms.forEach(platform => {
        const ms = data[platform.key] || 0;
        const isDone = ms >= QUOTA_MS;
        const timeStr = formatTime(ms);
        
        html += `
        <div class="platform">
            <div class="platform-name">${platform.name}</div>
            <div class="platform-time ${isDone ? 'done' : 'pending'}">
                ${timeStr} / 60 min
            </div>
        </div>
        `;
    });
    
    container.innerHTML = html;
    document.getElementById('last-update').textContent = new Date().toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'});
}

function showError(message) {
    const container = document.getElementById('stats-container');
    container.innerHTML = `<div class="error">${message}</div>`;
    document.getElementById('last-update').textContent = 'Error';
}

async function fetchStats() {
    try {
        const response = await fetch(DAEMON_URL);
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`);
        }
        const data = await response.json();
        updateUI(data);
    } catch (error) {
        console.error('Error fetching stats:', error);
        showError(`No se pudo conectar al Daemon. ¿Está ejecutándose?<br><small>${error.message}</small>`);
    }
}

// Cargar datos inmediatamente
document.addEventListener('DOMContentLoaded', fetchStats);

// Actualizar cada 15 segundos mientras el popup esté abierto
setInterval(fetchStats, 15000);