@echo off
echo Inicializando módulo Go...
go mod init mhxx-save-manager

echo.
echo Compilando MHXX Save Manager...

:: Limpiar carpeta dist anterior si existe
if exist "dist" (
    echo 🗑️  Eliminando carpeta dist anterior...
    rmdir /s /q dist
)

:: Crear carpeta dist
mkdir dist

echo 🔨 Compilando aplicación...
go build -ldflags="-s -w" -o dist/mhxx-save-manager.exe

:: Crear estructura de carpetas en dist
mkdir dist\db
mkdir dist\backup

:: Copiar archivos de configuración si existen
if exist "config.json" (
    echo 📄 Copiando config.json...
    copy config.json dist\
)

if exist "dbs" (
    echo 🔧 Copiando ADB personal...
    xcopy dbs dist\dbs /E /I /Y
)

if exist "README.md" (
    echo 📖 Copiando documentación...
    copy README.md dist\
)

if exist dist/mhxx-save-manager.exe (
    echo.
    echo ✅ ¡Compilación exitosa!
    echo 📁 Ejecutable: dist\mhxx-save-manager.exe
    echo 📁 Base de datos: dist\db\
    if exist "dbs" (
        echo 📁 ADB personal: dist\dbs\
    )
    echo 📁 Backups: dist\backup\
    echo.
    echo Puedes ejecutarlo con: dist\mhxx-save-manager.exe
    echo.
    echo 📂 Contenido de la carpeta dist:
    dir dist /B
) else (
    echo.
    echo ❌ Error en la compilación
    echo 💡 Verifica que Go esté instalado correctamente
)

pause