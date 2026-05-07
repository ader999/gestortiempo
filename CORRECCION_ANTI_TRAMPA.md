# CORRECCIÓN ANTI-TRAMPA - SISTEMA DE CÓDIGOS X.A.N.A.

## 🚨 **PROBLEMA IDENTIFICADO**

### **Escenario Vulnerable:**
1. **12:00 PM** → Requiere 1 hora de estudio
2. **Usuario estudia 1 hora** → Genera código de desbloqueo
3. **Usuario NO usa código** → Sigue bloqueado
4. **16:00 PM** → Requisito aumenta a 3 horas
5. **Usuario solo tiene 1 hora** → Debería seguir bloqueado
6. **PERO** el código de 1 hora sigue existiendo → **PUEDE DESBLOQUEARSE CON SOLO 1 HORA**

### **Agujero de Seguridad:**
- Códigos no se invalidaban al aumentar requisitos
- Código de 1 hora servía para requisitos de 3 horas
- Sistema permitía "trampa temporal"

## 🛡️ **SOLUCIÓN IMPLEMENTADA**

### **1. Eliminación de Códigos al Entrar en Bloqueo**
```python
def delete_unlock_code():
    """Elimina el código de desbloqueo de hoy."""
    today = datetime.now().strftime("%Y-%m-%d")
    conn = sqlite3.connect(DB_FILE)
    c = conn.cursor()
    c.execute("DELETE FROM unlock_codes WHERE date = ?", (today,))
    conn.commit()
    conn.close()
    print(f"👁️ Código de desbloqueo eliminado para hoy.")
```

**Cuando el sistema entra en bloqueo:**
```python
if should_lock:
    apply_total_lockdown()
    delete_unlock_code()  # ← NUEVO: Elimina código existente
```

### **2. Generación Condicional de Códigos**
```python
# Solo generar código si se cumplen los requisitos ACTUALES
if done_count >= required_done and required_done > 0:
    if get_today_unlock_code() is None:
        generate_unlock_code()
else:
    # Si no cumple requisitos actuales, eliminar código existente
    delete_unlock_code()
```

### **3. Verificación de Requisitos por Hora**
```python
# Requisitos actuales basados en hora
required_done = 1 if now.hour >= 12 and now.hour < 16 else 3 if now.hour >= 16 else 0
```

### **4. Nuevos Endpoints de Validación**

#### **GET /api/validate_code**
```json
{
  "code_exists": true,
  "code": "123456",
  "is_valid": false,
  "done_count": 1,
  "required_count": 3,
  "current_hour": 16,
  "message": "Código no válido para requisitos actuales"
}
```

#### **POST /api/check_code**
```json
// Request
{"code": "123456"}

// Response
{
  "code_matches": true,
  "meets_requirements": false,
  "is_valid": false,
  "done_count": 1,
  "required_count": 3,
  "current_hour": 16,
  "message": "Código inválido o no cumple requisitos."
}
```

**Si `is_valid: true` → Sistema se desbloquea automáticamente**

## 🔄 **FLUJO CORREGIDO**

### **Escenario 1: Cumple 1 hora a las 2 PM**
1. 12:00 PM → Bloqueo activado (0 horas)
2. 13:00 PM → Usuario estudia 1 hora
3. Sistema verifica: 1 hora ≥ 1 hora requerida ✓
4. **Genera código** → "123456"
5. Usuario puede desbloquear

### **Escenario 2: No usa código, llegan las 4 PM**
1. 16:00 PM → Requisito aumenta a 3 horas
2. Sistema verifica: 1 hora < 3 horas requeridas ✗
3. **Entra en bloqueo** (si no estaba)
4. **Elimina código** "123456"
5. Usuario NO puede desbloquear con código viejo

### **Escenario 3: Cumple 3 horas a las 5 PM**
1. Usuario estudia 2 horas más (total: 3 horas)
2. Sistema verifica: 3 horas ≥ 3 horas requeridas ✓
3. **Genera NUEVO código** → "789012"
4. Usuario puede desbloquear con código nuevo

## 📊 **REGLAS POR HORA**

| Hora       | Requisito | Código Válido Si... |
|------------|-----------|---------------------|
| 00:00-11:59| 0 horas   | No se generan códigos |
| 12:00-15:59| 1 hora    | ≥ 1 hora completada |
| 16:00-23:59| 3 horas   | ≥ 3 horas completadas |

## 🧪 **PRUEBAS**

### **Script de prueba:**
```bash
cd /home/overader/Proyectos/XANA
python3 test_codigo_trampa.py
```

### **Pruebas manuales:**
```bash
# Verificar estado del código
curl http://127.0.0.1:9998/api/validate_code

# Intentar desbloquear con código
curl -X POST http://127.0.0.1:9998/api/check_code \
  -H "Content-Type: application/json" \
  -d '{"code":"123456"}'
```

## 📁 **ARCHIVOS MODIFICADOS**

### **`xana_daemon.py` - Cambios:**
1. **Nueva función**: `delete_unlock_code()`
2. **Lógica en `enforcer_loop()`**: Elimina/genera códigos condicionalmente
3. **Nuevos endpoints**: `/api/validate_code` y `/api/check_code`
4. **Verificación por hora**: Códigos solo válidos para requisitos actuales

### **Archivos nuevos:**
- `test_codigo_trampa.py` - Simulación del escenario
- `CORRECCION_ANTI_TRAMPA.md` - Esta documentación

## 🎯 **RESULTADO**

✅ **Códigos ahora son temporales y contextuales**  
✅ **No se puede usar código de 1 hora para requisitos de 3 horas**  
✅ **Sistema verifica requisitos ACTUALES al validar**  
✅ **Desbloqueo automático solo si código es válido PARA AHORA**  
✅ **Interfaz muestra estado de validez del código**

## 🔧 **ACTIVACIÓN**

```bash
# 1. Reiniciar daemon
cd /home/overader/Proyectos/XANA/daemon
pkill -f xana_daemon.py
python3 xana_daemon.py

# 2. Probar
curl http://127.0.0.1:9998/api/validate_code
```

**El sistema ahora es a prueba de trampas temporales.** 👁️