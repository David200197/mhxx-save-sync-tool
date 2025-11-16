# MHXX Save Sync Tool

Una herramienta para sincronizar partidas guardadas de Monster Hunter XX entre PC (cualquier emulador de 3DS) y Android (cualquier emulador de 3DS Android).

## 🎯 Características

- **Sincronización bidireccional** entre PC y Android
- **Sistema de backups automáticos** con historial
- **Soporte para ADB** para transferencia con dispositivos Android
- **Interfaz de línea de comandos** fácil de usar
- **Gestión inteligente de backups** (mantiene los 10 más recientes)
- **Diagnóstico de conexión ADB** integrado

## 📋 Requisitos

### Para PC:

- **Cualquier emulador de 3DS** instalado
- **Windows** (compatible con otras plataformas con ajustes)
- **Conexión USB** para sincronización con Android

### Para Android:

- **Cualquier emulador de 3DS Android** instalado
- **Depuración USB** habilitada
- **Conexión USB** al PC

## 🚀 Instalación

1. **Descarga el ejecutable** o compila desde el código fuente
2. **Coloca el ADB** (opcional):
   - Crea una carpeta `dbs` en el mismo directorio
   - Coloca `adb.exe` en `dbs/` o `dbs/platform-tools/`

## ⚙️ Configuración Inicial

### Primera Ejecución:

Al ejecutar por primera vez, el programa guiará through la configuración:

1. **Ruta de PC**:

   - Depende del emulador de 3DS que uses
   - Generalmente en la carpeta de datos de guardado del emulador
   - Consulta la documentación de tu emulador de 3DS específico

2. **Ruta de Android**:
   - Formato: `adb:/ruta/completa/hasta/user`
   - Ejemplo: `adb:/sdcard/[nombre-emulador]/sdmc/Nintendo 3DS/.../user`

### Configurar ADB en Android:

1. **Habilitar Depuración USB**:

   - Ajustes → Acerca del teléfono → Tocar "Número de compilación" 7 veces
   - Ajustes → Opciones de desarrollador → Activar "Depuración USB"

2. **Conectar dispositivo**:
   - Conectar por USB
   - Aceptar conexión ADB en el teléfono
   - Marcar "Siempre permitir desde este equipo"

## 🎮 Uso

### Menú Principal:

```
=== MHXX Save Sync Tool ===
1. Configurar rutas
2. Sincronizar partidas
3. Crear backup manual
4. Restaurar backup
5. Información del sistema
6. Limpiar backups antiguos
7. Diagnosticar conexión ADB
8. Salir
```

### Funciones Principales:

#### 1. Sincronizar Partidas

- **PC → Android**: Copia partidas de PC a Android
- **Android → PC**: Copia partidas de Android a PC
- **Backup automático**: Crea respaldo antes de sincronizar

#### 2. Gestión de Backups

- **Backup inicial**: Se crea automáticamente en la primera configuración
- **Backups automáticos**: Se crean antes de cada sincronización
- **Backups manuales**: Creación bajo demanda con nombre personalizado

#### 3. Restauración

- Restaurar desde cualquier backup creado
- Opciones: Solo PC, Solo Android, o Ambos

## 📁 Estructura de Archivos

```
mhxx-save-sync/
├── config.json              # Configuración de rutas
├── db/
│   └── sync_history.json    # Historial de sincronizaciones
└── backup/
    ├── initial/             # Backup inicial
    │   ├── pc/
    │   └── android/
    └── automatic/           # Backups automáticos
        ├── 2024-01-01_12-00-00/
        └── ...
```

## 🔧 Solución de Problemas

### Problemas con ADB:

1. **Usar opción 7**: "Diagnosticar conexión ADB"
2. **Verificar depuración USB**: Asegurarse de estar habilitada
3. **Revisar conexión USB**: Probar con otro cable/puerto
4. **Reinstalar drivers ADB** si es necesario

### Rutas incorrectas:

1. **En PC**: Consultar la documentación de tu emulador de 3DS para encontrar la carpeta de guardados
2. **En Android**: Verificar la ruta en la configuración de almacenamiento de tu emulador de 3DS Android

## 💡 Consejos

- **Sincroniza regularmente** para mantener partidas actualizadas
- **Crea backups manuales** antes de cambios importantes
- **Verifica las rutas** si cambias de emulador de 3DS
- **Usa el diagnóstico ADB** si tienes problemas de conexión

## 🛠️ Desarrollo

### Compilar desde código:

```bash
go build -o mhxx-sync.exe main.go
```

### Estructura del código:

- `main()`: Función principal y menú
- `syncSaves()`: Lógica de sincronización
- `ADB functions`: Manejo de conexión Android
- `Backup functions`: Gestión de respaldos

## 📄 Licencia

Este proyecto es para uso personal. Monster Hunter XX es propiedad de Capcom.

## 🤝 Contribuciones

Las contribuciones son bienvenidas. Por favor, reporta issues y sugerencias.

---

**¡Disfruta de Monster Hunter XX en múltiples plataformas!** 🎮
