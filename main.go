package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Config struct {
	PCPath      string `json:"pc_path"`
	AndroidPath string `json:"android_path"`
}

type SyncHistory struct {
	LastSource string    `json:"last_source"`
	LastSync   time.Time `json:"last_sync"`
}

const (
	configFile    = "config.json"
	historyFile   = "db/sync_history.json" // Cambiado a carpeta db
	initialBackup = "backup/initial"
	autoBackup    = "backup/automatic"
)

func main() {
	fmt.Println("=== MHXX Save Sync Tool ===")

	// Crear directorios necesarios
	os.MkdirAll(initialBackup, 0755)
	os.MkdirAll(autoBackup, 0755)
	os.MkdirAll("db", 0755) // Crear carpeta db para el historial

	config := loadConfig()

	for {
		showMenu(config)
		choice := getInput("Selecciona una opción: ")

		switch choice {
		case "1":
			configurePaths(config)
		case "2":
			if verifyPaths(config) {
				syncSaves(config)
				cleanupOldBackups()
			} else {
				fmt.Println("❌ Verifica las rutas antes de sincronizar")
			}
		case "3":
			if verifyPaths(config) {
				createBackup(config)
			} else {
				fmt.Println("❌ Verifica las rutas antes de crear backup")
			}
		case "4":
			restoreBackup(config)
		case "5":
			showSystemInfo()
		case "6":
			cleanupOldBackups()
		case "7":
			debugADBConnection()
		case "8":
			fmt.Println("¡Hasta luego!")
			return

		default:
			fmt.Println("Opción inválida")
		}
	}
}

// ========== FUNCIONES ADB MEJORADAS ==========

// Función para encontrar ADB en carpeta dbs o usar el del sistema
func findADB() string {
	// Primero verificar si existe carpeta dbs con adb
	if _, err := os.Stat("dbs"); err == nil {
		// Buscar adb.exe en dbs
		adbPaths := []string{
			"dbs/adb.exe",
			"dbs/platform-tools/adb.exe",
			"dbs/adb",
		}

		for _, path := range adbPaths {
			if _, err := os.Stat(path); err == nil {
				fmt.Printf("✅ ADB encontrado en: %s\n", path)
				return path
			}
		}
	}

	// Si no se encuentra en dbs, usar el del sistema PATH
	fmt.Printf("ℹ️  Usando ADB del sistema PATH\n")
	return "adb"
}

func isADBPath(path string) bool {
	return strings.HasPrefix(path, "adb:")
}

func validateADBPath(adbPath string) bool {
	androidPath := strings.TrimPrefix(adbPath, "adb:")

	fmt.Printf("🔍 Validando ruta ADB: %s\n", androidPath)

	// Usar ADB de dbs o del sistema
	adbCmd := findADB()

	// Verificar si ADB está funcionando
	cmd := exec.Command(adbCmd, "devices")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("❌ Error ejecutando ADB: %s\n", err)
		return false
	}

	if !strings.Contains(string(output), "device") {
		fmt.Printf("❌ No se detectaron dispositivos ADB\n")
		return false
	}

	fmt.Printf("✅ Dispositivo ADB detectado\n")

	// Método ultra-simple: intentar crear un test file temporal
	testCommand := fmt.Sprintf("touch \"%s/test_file.tmp\" && echo \"SUCCESS\" && rm \"%s/test_file.tmp\"", androidPath, androidPath)
	cmd = exec.Command(adbCmd, "shell", testCommand)
	output, err = cmd.CombinedOutput()
	outputStr := string(output)

	if err == nil && strings.Contains(outputStr, "SUCCESS") {
		fmt.Printf("✅ Ruta Android válida y con permisos de escritura: %s\n", androidPath)
		return true
	}

	// Si falla, intentar solo lectura
	fmt.Printf("⚠️  Intentando verificación de solo lectura...\n")
	cmd = exec.Command(adbCmd, "shell", "ls", "-la", filepath.Dir(androidPath))
	output, err = cmd.CombinedOutput()
	if err == nil {
		fmt.Printf("📁 Contenido del directorio padre:\n%s\n", string(output))

		// Buscar nuestra carpeta en el listado
		targetFolder := filepath.Base(androidPath)
		if strings.Contains(string(output), targetFolder) {
			fmt.Printf("✅ La carpeta %s existe\n", targetFolder)
			return true
		}
	}

	fmt.Printf("❌ No se pudo validar la ruta Android\n")
	fmt.Printf("📋 Último error: %s\n", err)
	fmt.Printf("📋 Output: %s\n", outputStr)
	return false
}

func debugADBConnection() {
	fmt.Println("\n--- Diagnóstico ADB ---")

	adbCmd := findADB()
	fmt.Printf("🔧 Usando: %s\n", adbCmd)

	// Verificar dispositivos
	cmd := exec.Command(adbCmd, "devices")
	output, _ := cmd.CombinedOutput()
	fmt.Printf("📱 Dispositivos:\n%s\n", string(output))

	// Verificar almacenamiento
	cmd = exec.Command(adbCmd, "shell", "ls -la /sdcard/")
	output, _ = cmd.CombinedOutput()
	fmt.Printf("📁 Almacenamiento (/sdcard):\n%s\n", string(output))

	// Verificar si existe carpeta del emulador
	cmd = exec.Command(adbCmd, "shell", "find /sdcard/ -name \"*3ds*\" -type d")
	output, _ = cmd.CombinedOutput()
	fmt.Printf("🔍 Buscando emulador de 3DS:\n%s\n", string(output))
}

func copyDirectoryADB(sourceADB, destination string) error {
	androidPath := strings.TrimPrefix(sourceADB, "adb:")

	fmt.Printf("📥 Descargando desde Android: %s\n", androidPath)

	// Crear directorio destino
	if err := os.MkdirAll(destination, 0755); err != nil {
		return fmt.Errorf("error creando directorio destino: %s", err)
	}

	// Verificar que la ruta existe
	if !validateADBPath(sourceADB) {
		return fmt.Errorf("la ruta no existe en el dispositivo Android")
	}

	return copyDirectoryADBDirect(androidPath, destination)
}

func copyDirectoryADBDirect(androidPath, destination string) error {
	fmt.Printf("🔄 Usando método directo de descarga...\n")

	adbCmd := findADB()

	// Listar archivos usando comillas en el shell command
	listCommand := fmt.Sprintf("ls \"%s\"", androidPath)
	cmd := exec.Command(adbCmd, "shell", listCommand)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("error listando contenido del directorio: %s", err)
	}

	files := strings.Split(strings.TrimSpace(string(output)), "\n")

	// Filtrar archivos vacíos
	var validFiles []string
	for _, file := range files {
		if strings.TrimSpace(file) != "" {
			validFiles = append(validFiles, file)
		}
	}

	fmt.Printf("📁 Encontrados %d archivos en el directorio\n", len(validFiles))

	if len(validFiles) == 0 {
		return fmt.Errorf("el directorio está vacío")
	}

	successCount := 0
	for _, file := range validFiles {
		file = strings.TrimSpace(file)
		if file == "" {
			continue
		}

		// Construir rutas completas con comillas
		fullPath := fmt.Sprintf("\"%s/%s\"", androidPath, file)
		dstPath := filepath.Join(destination, file)

		fmt.Printf("📥 Descargando: %s\n", file)

		// Descargar archivo individual - ADB pull maneja las comillas internamente
		cmd := exec.Command(adbCmd, "pull", fullPath, dstPath)
		if output, err := cmd.CombinedOutput(); err != nil {
			fmt.Printf("⚠️  Error descargando %s: %s\n", file, err)
			if len(output) > 0 {
				fmt.Printf("📋 Output: %s\n", string(output))
			}

			// Intentar sin comillas como fallback
			fmt.Printf("🔄 Intentando método alternativo...\n")
			cmd := exec.Command(adbCmd, "pull", androidPath+"/"+file, dstPath)
			if _, err := cmd.CombinedOutput(); err != nil {
				fmt.Printf("❌ Error también con método alternativo: %s\n", err)
			} else {
				successCount++
				fmt.Printf("✅ Descargado (método alternativo): %s\n", file)
			}
		} else {
			successCount++
			fmt.Printf("✅ Descargado: %s\n", file)
		}
	}

	fmt.Printf("✅ Descargados %d de %d archivos\n", successCount, len(validFiles))

	if successCount == 0 {
		return fmt.Errorf("no se pudo descargar ningún archivo")
	}

	return nil
}

func copyToADB(source, destinationADB string) error {
	androidPath := strings.TrimPrefix(destinationADB, "adb:")

	adbCmd := findADB()

	fmt.Printf("📤 Subiendo a Android: %s\n", androidPath)

	// Verificar que el directorio origen existe
	if _, err := os.Stat(source); os.IsNotExist(err) {
		return fmt.Errorf("el directorio origen no existe: %s", source)
	}

	// Crear directorio en Android con comillas
	shellCommand := fmt.Sprintf("mkdir -p \"%s\"", androidPath)
	cmd := exec.Command(adbCmd, "shell", shellCommand)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("error creando directorio en Android: %s - %s", err, string(output))
	}

	// Listar archivos locales
	localFiles, err := os.ReadDir(source)
	if err != nil {
		return fmt.Errorf("error leyendo directorio local: %s", err)
	}

	fmt.Printf("📁 Encontrados %d archivos locales para subir\n", len(localFiles))

	successCount := 0
	for _, file := range localFiles {
		if file.IsDir() {
			continue
		}

		localPath := filepath.Join(source, file.Name())
		// Para la ruta remota, usar formato con comillas
		remotePath := fmt.Sprintf("\"%s/%s\"", androidPath, file.Name())

		fmt.Printf("📤 Subiendo: %s\n", file.Name())

		// Subir archivo individual
		cmd := exec.Command(adbCmd, "push", localPath, remotePath)
		if output, err := cmd.CombinedOutput(); err != nil {
			fmt.Printf("⚠️  Error subiendo %s: %s\n", file.Name(), err)
			if len(output) > 0 {
				fmt.Printf("📋 Output: %s\n", string(output))
			}

			// Intentar sin comillas como fallback
			cmd := exec.Command(adbCmd, "push", localPath, androidPath+"/"+file.Name())
			if _, err := cmd.CombinedOutput(); err != nil {
				fmt.Printf("❌ Error también con método alternativo: %s\n", err)
			} else {
				successCount++
				fmt.Printf("✅ Subido (método alternativo): %s\n", file.Name())
			}
		} else {
			successCount++
			fmt.Printf("✅ Subido: %s\n", file.Name())
		}
	}

	fmt.Printf("✅ Subidos %d de %d archivos\n", successCount, len(localFiles))

	if successCount == 0 {
		return fmt.Errorf("no se pudo subir ningún archivo")
	}

	return nil
}

// ========== FUNCIONES PRINCIPALES ==========

func loadConfig() *Config {
	config := &Config{}

	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		fmt.Println("Primera ejecución detectada...")
		initialSetup(config)
	} else {
		file, err := os.ReadFile(configFile)
		if err != nil {
			fmt.Println("❌ Error cargando configuración:", err)
			initialSetup(config)
		} else {
			json.Unmarshal(file, config)
		}
	}

	return config
}

func initialSetup(config *Config) {
	fmt.Println("Configuración inicial requerida")

	// Mostrar información detallada para PC
	fmt.Println("\n📁 CONFIGURACIÓN DE RUTA DE PC:")
	fmt.Println("La ruta de guardado de Monster Hunter XX en PC depende del emulador de 3DS que uses:")
	fmt.Println("")
	fmt.Println("💡 Consejo: Consulta la documentación de tu emulador de 3DS específico")
	fmt.Println("   para encontrar la carpeta de datos de guardado exacta")

	// Ruta PC
	config.PCPath = getInput("\nIngresa la ruta de PC: ")

	// Mostrar información detallada para Android
	fmt.Println("\n📱 CONFIGURACIÓN DE RUTA DE ANDROID:")
	fmt.Println("Para Android, necesitas usar ADB. Sigue estos pasos:")
	fmt.Println("")
	fmt.Println("1. HABILITA DEPURACIÓN USB:")
	fmt.Println("   - Ve a Ajustes > Acerca del teléfono")
	fmt.Println("   - Toca 'Número de compilación' 7 veces")
	fmt.Println("   - Regresa a Ajustes > Opciones de desarrollador")
	fmt.Println("   - Activa 'Depuración USB'")
	fmt.Println("")
	fmt.Println("2. ENCUENTRA LA RUTA:")
	fmt.Println("   - La ruta depende del emulador de 3DS Android que uses")
	fmt.Println("   - Consulta la configuración de almacenamiento de tu emulador")
	fmt.Println("")
	fmt.Println("3. FORMATO CORRECTO:")
	fmt.Println("   Usa: adb:/ruta/completa/hasta/user")
	fmt.Println("   Ejemplo: adb:/sdcard/[nombre-emulador]/sdmc/Nintendo 3DS/.../user")
	fmt.Println("")
	fmt.Println("4. CONEXIÓN:")
	fmt.Println("   - Conecta tu teléfono por USB")
	fmt.Println("   - Acepta la conexión ADB cuando aparezca")
	fmt.Println("   - Marca 'Siempre permitir desde este equipo'")

	// Ruta Android con opciones
	config.AndroidPath = getInput("Ingresa la ruta de Android (usar 'adb:' para ADB): ")

	saveConfig(config)

	// Verificar configuración inicial
	fmt.Println("\n🔍 Verificando configuración inicial...")
	if verifyPaths(config) {
		fmt.Println("✅ Configuración inicial exitosa")
		createInitialBackup(config)
	} else {
		fmt.Println("⚠️  Configuración completada, pero algunas rutas necesitan verificación")
		fmt.Println("💡 Puedes usar la opción 'Diagnosticar ADB' en el menú principal")
	}
}

func createInitialBackup(config *Config) {
	backupPC := filepath.Join(initialBackup, "pc")
	backupAndroid := filepath.Join(initialBackup, "android")

	os.MkdirAll(backupPC, 0755)
	os.MkdirAll(backupAndroid, 0755)

	fmt.Printf("💾 Creando backup inicial de PC...\n")
	// Backup PC
	if err := copyDirectory(config.PCPath, backupPC); err != nil {
		fmt.Printf("❌ Error creando backup PC inicial: %s\n", err)
	} else {
		fmt.Printf("✅ Backup PC inicial creado\n")
	}

	fmt.Printf("💾 Creando backup inicial de Android...\n")
	// Backup Android
	if isADBPath(config.AndroidPath) {
		if err := copyDirectoryADB(config.AndroidPath, backupAndroid); err != nil {
			fmt.Printf("❌ Error creando backup Android inicial: %s\n", err)
		} else {
			fmt.Printf("✅ Backup Android inicial creado\n")
		}
	} else {
		if err := copyDirectory(config.AndroidPath, backupAndroid); err != nil {
			fmt.Printf("❌ Error creando backup Android inicial: %s\n", err)
		} else {
			fmt.Printf("✅ Backup Android inicial creado\n")
		}
	}

	fmt.Println("✅ Backup inicial creado en:", initialBackup)
}

func syncSaves(config *Config) {
	history := loadSyncHistory()

	createAutoBackup(config)

	if history.LastSource != "" && time.Since(history.LastSync).Hours() < 24 {
		// Cambio aquí: sugerir la dirección CONTRARIA a la última
		oppositeDirection := getOppositePath(history.LastSource, config)
		useOpposite := strings.ToLower(getInput(
			fmt.Sprintf("¿Sincronizar en dirección contraria? (%s → %s) (s/n): ",
				oppositeDirection,
				history.LastSource),
		))

		if useOpposite == "s" || useOpposite == "si" {
			performSync(oppositeDirection, history.LastSource, config)
			saveSyncHistory(oppositeDirection)
			return
		}
	}

	fmt.Println("1. PC → Android")
	fmt.Println("2. Android → PC")
	choice := getInput("Selecciona dirección: ")

	switch choice {
	case "1":
		performSync("pc", "android", config)
		saveSyncHistory("pc")
	case "2":
		performSync("android", "pc", config)
		saveSyncHistory("android")
	default:
		fmt.Println("Opción inválida")
	}
}

func performSync(source, destination string, config *Config) {
	var sourcePath, destPath string
	var sourceIsADB, destIsADB bool

	if source == "pc" {
		sourcePath = config.PCPath
		destPath = config.AndroidPath
		sourceIsADB = false
		destIsADB = isADBPath(config.AndroidPath)
	} else {
		sourcePath = config.AndroidPath
		destPath = config.PCPath
		sourceIsADB = isADBPath(config.AndroidPath)
		destIsADB = false
	}

	fmt.Printf("🔄 Sincronizando: %s → %s\n", getPathName(sourcePath), getPathName(destPath))

	if !verifyPaths(config) {
		fmt.Println("❌ Error: Las rutas no son válidas")
		return
	}

	// Sincronización según tipos de rutas
	if sourceIsADB && !destIsADB {
		// Android (ADB) → PC
		fmt.Printf("📥 Sincronizando Android → PC\n")
		if err := copyDirectoryADB(sourcePath, destPath); err != nil {
			fmt.Printf("❌ Error sincronizando Android → PC: %s\n", err)
			return
		}
	} else if !sourceIsADB && destIsADB {
		// PC → Android (ADB)
		fmt.Printf("📤 Sincronizando PC → Android\n")
		if err := copyToADB(sourcePath, destPath); err != nil {
			fmt.Printf("❌ Error sincronizando PC → Android: %s\n", err)
			return
		}
	} else if !sourceIsADB && !destIsADB {
		// PC → PC (local)
		fmt.Printf("📂 Sincronizando local PC → PC\n")
		if err := os.RemoveAll(destPath); err != nil {
			fmt.Printf("❌ Error limpiando destino: %s\n", err)
			return
		}
		if err := copyDirectory(sourcePath, destPath); err != nil {
			fmt.Printf("❌ Error en sincronización local: %s\n", err)
			return
		}
	} else {
		fmt.Println("❌ Sincronización ADB→ADB no soportada")
		return
	}

	fmt.Println("✅ Sincronización completada")
}

func createAutoBackup(config *Config) {
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	backupDir := filepath.Join(autoBackup, timestamp)

	os.MkdirAll(filepath.Join(backupDir, "pc"), 0755)
	os.MkdirAll(filepath.Join(backupDir, "android"), 0755)

	fmt.Printf("💾 Creando backup automático de PC...\n")
	// Backup PC
	if err := copyDirectory(config.PCPath, filepath.Join(backupDir, "pc")); err != nil {
		fmt.Printf("❌ Error en backup PC: %s\n", err)
	}

	fmt.Printf("💾 Creando backup automático de Android...\n")
	// Backup Android
	if isADBPath(config.AndroidPath) {
		if err := copyDirectoryADB(config.AndroidPath, filepath.Join(backupDir, "android")); err != nil {
			fmt.Printf("❌ Error en backup Android: %s\n", err)
		}
	} else {
		if err := copyDirectory(config.AndroidPath, filepath.Join(backupDir, "android")); err != nil {
			fmt.Printf("❌ Error en backup Android: %s\n", err)
		}
	}

	fmt.Println("✅ Backup automático creado:", backupDir)
}

func createBackup(config *Config) {
	name := getInput("Nombre del backup: ")
	if name == "" {
		fmt.Println("❌ El nombre no puede estar vacío")
		return
	}

	backupDir := filepath.Join("backup", name)
	os.MkdirAll(filepath.Join(backupDir, "pc"), 0755)
	os.MkdirAll(filepath.Join(backupDir, "android"), 0755)

	fmt.Printf("💾 Creando backup manual de PC...\n")
	// Backup PC
	if err := copyDirectory(config.PCPath, filepath.Join(backupDir, "pc")); err != nil {
		fmt.Printf("❌ Error copiando PC: %s\n", err)
		return
	}

	fmt.Printf("💾 Creando backup manual de Android...\n")
	// Backup Android
	if isADBPath(config.AndroidPath) {
		if err := copyDirectoryADB(config.AndroidPath, filepath.Join(backupDir, "android")); err != nil {
			fmt.Printf("❌ Error copiando Android: %s\n", err)
			return
		}
	} else {
		if err := copyDirectory(config.AndroidPath, filepath.Join(backupDir, "android")); err != nil {
			fmt.Printf("❌ Error copiando Android: %s\n", err)
			return
		}
	}

	fmt.Println("✅ Backup creado:", backupDir)
}

func restoreBackup(config *Config) {
	backups := listBackups()

	if len(backups) == 0 {
		fmt.Println("No hay backups disponibles")
		return
	}

	fmt.Println("Backups disponibles:")
	for i, backup := range backups {
		fmt.Printf("%d. %s\n", i+1, backup)
	}

	choice := getInput("Selecciona backup a restaurar: ")
	var index int
	fmt.Sscanf(choice, "%d", &index)

	if index < 1 || index > len(backups) {
		fmt.Println("Selección inválida")
		return
	}

	selectedBackup := backups[index-1]

	fmt.Println("¿Qué restaurar?")
	fmt.Println("1. Solo PC")
	fmt.Println("2. Solo Android")
	fmt.Println("3. Ambos")
	restoreChoice := getInput("Selecciona: ")

	backupPath := filepath.Join("backup", selectedBackup)

	switch restoreChoice {
	case "1":
		fmt.Printf("🔄 Restaurando PC desde backup...\n")
		if err := copyDirectory(filepath.Join(backupPath, "pc"), config.PCPath); err != nil {
			fmt.Printf("❌ Error restaurando PC: %s\n", err)
			return
		}
	case "2":
		fmt.Printf("🔄 Restaurando Android desde backup...\n")
		if isADBPath(config.AndroidPath) {
			if err := copyToADB(filepath.Join(backupPath, "android"), config.AndroidPath); err != nil {
				fmt.Printf("❌ Error restaurando Android: %s\n", err)
				return
			}
		} else {
			if err := copyDirectory(filepath.Join(backupPath, "android"), config.AndroidPath); err != nil {
				fmt.Printf("❌ Error restaurando Android: %s\n", err)
				return
			}
		}
	case "3":
		fmt.Printf("🔄 Restaurando ambos desde backup...\n")
		if err := copyDirectory(filepath.Join(backupPath, "pc"), config.PCPath); err != nil {
			fmt.Printf("❌ Error restaurando PC: %s\n", err)
			return
		}
		if isADBPath(config.AndroidPath) {
			if err := copyToADB(filepath.Join(backupPath, "android"), config.AndroidPath); err != nil {
				fmt.Printf("❌ Error restaurando Android: %s\n", err)
				return
			}
		} else {
			if err := copyDirectory(filepath.Join(backupPath, "android"), config.AndroidPath); err != nil {
				fmt.Printf("❌ Error restaurando Android: %s\n", err)
				return
			}
		}
	default:
		fmt.Println("Opción inválida")
		return
	}

	fmt.Println("✅ Backup restaurado")
}

// ========== FUNCIONES AUXILIARES ==========

func saveConfig(config *Config) {
	file, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		fmt.Println("❌ Error guardando configuración:", err)
		return
	}

	err = os.WriteFile(configFile, file, 0644)
	if err != nil {
		fmt.Println("❌ Error escribiendo archivo de configuración:", err)
		return
	}

	fmt.Println("✅ Configuración guardada")
}

func loadSyncHistory() *SyncHistory {
	history := &SyncHistory{}

	// Asegurar que la carpeta db existe
	os.MkdirAll("db", 0755)

	if _, err := os.Stat(historyFile); os.IsNotExist(err) {
		return history
	}

	file, err := os.ReadFile(historyFile)
	if err != nil {
		fmt.Println("❌ Error cargando historial:", err)
		return history
	}

	json.Unmarshal(file, history)
	return history
}

func saveSyncHistory(source string) {
	// Asegurar que la carpeta db existe
	os.MkdirAll("db", 0755)

	history := &SyncHistory{
		LastSource: source,
		LastSync:   time.Now(),
	}

	file, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		fmt.Println("❌ Error guardando historial:", err)
		return
	}

	err = os.WriteFile(historyFile, file, 0644)
	if err != nil {
		fmt.Println("❌ Error escribiendo archivo de historial:", err)
		return
	}
}

func listBackups() []string {
	backups := []string{}

	entries, err := os.ReadDir("backup")
	if err != nil {
		return backups
	}

	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "initial" && entry.Name() != "automatic" {
			backups = append(backups, entry.Name())
		}
	}

	sort.Sort(sort.Reverse(sort.StringSlice(backups)))
	return backups
}

func configurePaths(config *Config) {
	fmt.Println("\n--- Configurar Rutas ---")

	// Mostrar información para PC
	fmt.Println("\n📁 INFORMACIÓN PARA RUTA DE PC:")
	fmt.Println("💡 Para encontrar la ruta de guardado en PC:")
	fmt.Println("   Consulta la documentación de tu emulador de 3DS específico")
	fmt.Println("   para localizar la carpeta de datos de guardado")
	fmt.Println("")
	fmt.Println("📂 Rutas comunes en diferentes emuladores de 3DS:")
	fmt.Println("   - Generalmente en AppData/Roaming/ o Documents/")
	fmt.Println("   - Busca carpetas como 'sdmc', 'Nintendo 3DS', 'extdata'")
	fmt.Println("   - La ruta debería terminar en: .../extdata/00000000/00001971/user")

	fmt.Printf("\nRuta actual PC: %s\n", config.PCPath)
	newPCPath := getInput("Nueva ruta PC (enter para mantener actual): ")
	if newPCPath != "" {
		config.PCPath = newPCPath
	}

	// Mostrar información para Android
	fmt.Println("\n📱 INFORMACIÓN PARA RUTA DE ANDROID:")
	fmt.Println("💡 Para encontrar la ruta de guardado en Android:")
	fmt.Println("   1. Abre tu emulador de 3DS en el teléfono")
	fmt.Println("   2. Ve a Configuración → Almacenamiento")
	fmt.Println("   3. Busca la ruta donde se guardan los juegos")
	fmt.Println("   4. Las rutas comunes son:")
	fmt.Println("      - /sdcard/[nombre-emulador]/sdmc/Nintendo 3DS/.../user")
	fmt.Println("      - /storage/emulated/0/[nombre-emulador]/.../user")
	fmt.Println("   5. Usa el formato: adb:/ruta/completa/hasta/user")
	fmt.Println("")
	fmt.Println("🔧 CONFIGURACIÓN ADB:")
	fmt.Println("   - Asegúrate de tener ADB instalado")
	fmt.Println("   - Habilita 'Depuración USB' en tu teléfono")
	fmt.Println("   - Conecta tu teléfono por USB")
	fmt.Println("   - Acepta la conexión ADB en tu teléfono")

	fmt.Printf("\nRuta actual Android: %s\n", config.AndroidPath)
	newAndroidPath := getInput("Nueva ruta Android (enter para mantener actual): ")
	if newAndroidPath != "" {
		config.AndroidPath = newAndroidPath
	}

	saveConfig(config)

	// Verificar las nuevas rutas
	fmt.Println("\n🔍 Verificando nuevas rutas...")
	if verifyPaths(config) {
		fmt.Println("✅ Rutas configuradas correctamente")
		createNewInitial := strings.ToLower(getInput("¿Crear nuevo backup inicial? (s/n): "))
		if createNewInitial == "s" || createNewInitial == "si" {
			createInitialBackup(config)
		}
	} else {
		fmt.Println("❌ Algunas rutas no son válidas")
		fmt.Println("💡 Revisa la información anterior y corrige las rutas")
	}
}

func copyDirectory(src, dst string) error {
	fmt.Printf("📁 Copiando directorio: %s → %s\n", src, dst)

	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("el directorio origen no existe: %s", src)
	}

	err := os.MkdirAll(dst, 0755)
	if err != nil {
		return fmt.Errorf("error creando directorio destino: %s", err)
	}

	var fileCount int
	err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		if err := copyFile(path, dstPath); err != nil {
			return fmt.Errorf("error copiando archivo %s: %s", path, err)
		}
		fileCount++
		return nil
	})

	if err != nil {
		return err
	}

	fmt.Printf("✅ Copiados %d archivos\n", fileCount)
	return nil
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("error abriendo archivo origen: %s", err)
	}
	defer sourceFile.Close()

	err = os.MkdirAll(filepath.Dir(dst), 0755)
	if err != nil {
		return fmt.Errorf("error creando directorio para archivo: %s", err)
	}

	destinationFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("error creando archivo destino: %s", err)
	}
	defer destinationFile.Close()

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return fmt.Errorf("error copiando datos: %s", err)
	}

	sourceInfo, err := os.Stat(src)
	if err == nil {
		os.Chmod(dst, sourceInfo.Mode())
	}

	return nil
}

func listAutoBackups() []string {
	autoBackups := []string{}

	autoBackupDir := filepath.Join(autoBackup)
	entries, err := os.ReadDir(autoBackupDir)
	if err != nil {
		return autoBackups
	}

	for _, entry := range entries {
		if entry.IsDir() {
			autoBackups = append(autoBackups, entry.Name())
		}
	}

	sort.Sort(sort.Reverse(sort.StringSlice(autoBackups)))
	return autoBackups
}

func cleanupOldBackups() {
	autoBackups := listAutoBackups()

	if len(autoBackups) > 10 {
		fmt.Printf("🧹 Limpiando backups antiguos (manteniendo los 10 más recientes)\n")
		for i := 10; i < len(autoBackups); i++ {
			backupPath := filepath.Join(autoBackup, autoBackups[i])
			os.RemoveAll(backupPath)
			fmt.Printf("✅ Eliminado backup antiguo: %s\n", autoBackups[i])
		}
	}
}

func verifyPaths(config *Config) bool {
	fmt.Printf("🔍 Verificando rutas...\n")

	pcValid := validatePaths(config.PCPath)
	var androidValid bool

	if isADBPath(config.AndroidPath) {
		fmt.Printf("🔍 Verificando ruta Android (ADB)...\n")
		androidValid = validateADBPath(config.AndroidPath)
		if !androidValid {
			fmt.Println("❌ Problema con la ruta Android")
			fmt.Println("💡 Soluciones posibles:")
			fmt.Println("   - Verifica que el teléfono esté conectado por USB")
			fmt.Println("   - Asegúrate de haber aceptado la depuración USB")
			fmt.Println("   - Confirma que la ruta existe en tu teléfono")
			fmt.Println("   - Usa la opción 'Diagnosticar ADB' en el menú principal")
		}
	} else {
		fmt.Printf("🔍 Verificando ruta Android (local)...\n")
		androidValid = validatePaths(config.AndroidPath)
	}

	if !pcValid {
		fmt.Printf("❌ Ruta de PC no válida: %s\n", config.PCPath)
		fmt.Println("💡 Consulta la documentación de tu emulador de 3DS")
		fmt.Println("   para encontrar la ruta correcta de guardados")
	}

	if !androidValid {
		fmt.Printf("❌ Ruta de Android no válida: %s\n", config.AndroidPath)
	}

	return pcValid && androidValid
}

func showSystemInfo() {
	fmt.Println("\n--- Información del Sistema ---")
	fmt.Printf("Backup inicial: %s\n", initialBackup)
	fmt.Printf("Backups automáticos: %s\n", autoBackup)

	userBackups := listBackups()
	autoBackups := listAutoBackups()

	fmt.Printf("Backups manuales: %d\n", len(userBackups))
	fmt.Printf("Backups automáticos: %d\n", len(autoBackups))

	if len(autoBackups) > 0 {
		fmt.Printf("Último backup automático: %s\n", autoBackups[0])
	}
}

func showMenu(config *Config) {
	fmt.Printf("\n=== MHXX Save Sync Tool ===\n")
	fmt.Printf("PC: %s\n", config.PCPath)
	fmt.Printf("Android: %s\n", config.AndroidPath)
	fmt.Println("==========================")
	fmt.Println("1. Configurar rutas")
	fmt.Println("2. Sincronizar partidas")
	fmt.Println("3. Crear backup manual")
	fmt.Println("4. Restaurar backup")
	fmt.Println("5. Información del sistema")
	fmt.Println("6. Limpiar backups antiguos")
	fmt.Println("7. Diagnosticar conexión ADB")
	fmt.Println("8. Salir")
}

func getInput(prompt string) string {
	fmt.Print(prompt)
	var input string
	fmt.Scanln(&input)
	return input
}

func getOppositePath(source string, config *Config) string {
	if source == "pc" {
		return "android"
	}
	return "pc"
}

func getPathName(path string) string {
	if strings.Contains(path, "AppData") {
		return "PC"
	}
	if strings.HasPrefix(path, "adb:") {
		return "Android (ADB)"
	}
	return "Android"
}

func validatePaths(paths ...string) bool {
	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			fmt.Printf("❌ La ruta no existe: %s\n", path)
			return false
		}
		fmt.Printf("✅ Ruta válida: %s\n", path)
	}
	return true
}
