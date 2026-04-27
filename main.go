package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/term"
	"gopkg.in/ini.v1"
)

// Color constants
const (
	ColorReset  = "\033[0m"
	ColorDir    = "\033[1;34m" // Blue bold
	ColorExec   = "\033[1;32m" // Green bold
	ColorLink   = "\033[1;36m" // Cyan bold
	ColorPipe   = "\033[33m"   // Yellow
	ColorSocket = "\033[1;35m" // Magenta bold
	ColorDevice = "\033[1;33m" // Yellow bold
	ColorHidden = "\033[2m"    // Dim
)

type Colors struct {
	enabled bool
}

func (c *Colors) colorize(text string, color string, isHidden bool) string {
	if !c.enabled {
		return text
	}
	if isHidden {
		return ColorHidden + text + ColorReset
	}
	return color + text + ColorReset
}

func (c *Colors) getFileColor(info os.FileInfo) string {
	mode := info.Mode()
	switch {
	case mode.IsDir():
		return ColorDir
	case mode&os.ModeSymlink != 0:
		return ColorLink
	case mode&os.ModeNamedPipe != 0:
		return ColorPipe
	case mode&os.ModeSocket != 0:
		return ColorSocket
	case mode&os.ModeDevice != 0:
		return ColorDevice
	case mode&0111 != 0: // Executable
		return ColorExec
	default:
		return ColorReset
	}
}

func isTerminal() bool {
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}

func getTerminalSize() (int, int) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80, 24 // Default fallback
	}
	return width, height
}

type Filters struct {
	names map[string]bool
	globs []string
	regex []*regexp.Regexp
}

type Config struct {
	Filters         *Filters
	DefaultArgs     string
	Colors          *Colors
	InteractiveMode bool
}

type FileEntry struct {
	Name     string
	Info     os.FileInfo
	Path     string
	IsHidden bool
}

type Navigator struct {
	currentDir    string
	history       []string // Stack of visited directories
	config        *Config
	showAll       bool
	longList      bool
	selectedIndex int
	selectedPaths map[string]bool
	statusMessage string
	viewportTop   int
	viewportSize  int
}

func NewNavigator(startDir string, config *Config, showAll bool, longList bool) *Navigator {
	absPath, _ := filepath.Abs(startDir)
	return &Navigator{
		currentDir:    absPath,
		history:       []string{}, // Empty history initially
		config:        config,
		showAll:       showAll,
		longList:      longList,
		selectedIndex: 0,
		selectedPaths: make(map[string]bool),
		viewportTop:   0,
		viewportSize:  20, // Default viewport size
	}
}

func loadConfig() (*Config, error) {
	path := os.ExpandEnv("$HOME/.lsex.ini")
	cfg, err := ini.Load(path)
	if err != nil {
		return &Config{
			Filters:         &Filters{names: make(map[string]bool)},
			Colors:          &Colors{enabled: isTerminal()},
			InteractiveMode: false,
		}, nil
	}

	conf := &Config{
		Filters: &Filters{names: make(map[string]bool)},
		Colors:  &Colors{enabled: isTerminal()},
	}
	conf.DefaultArgs = cfg.Section("global").Key("default_args").MustString("")
	conf.InteractiveMode = cfg.Section("global").Key("interactive").MustBool(false)

	sec := cfg.Section("hide")
	for _, k := range sec.KeyStrings() {
		val := sec.Key(k).String()
		switch {
		case strings.HasPrefix(k, "name"):
			conf.Filters.names[val] = true
		case strings.HasPrefix(k, "glob"):
			conf.Filters.globs = append(conf.Filters.globs, val)
		case strings.HasPrefix(k, "regex"):
			if re, e := regexp.Compile(val); e == nil {
				conf.Filters.regex = append(conf.Filters.regex, re)
			}
		}
	}
	return conf, nil
}

func (f *Filters) shouldHide(path string, base string) bool {
	if f.names[base] {
		return true
	}
	for _, g := range f.globs {
		match, _ := filepath.Match(g, base)
		if match {
			return true
		}
	}
	for _, re := range f.regex {
		if re.MatchString(path) {
			return true
		}
	}
	return false
}

func (n *Navigator) changeDirectory(newDir string) {
	// Only add to history if it's different from current directory
	if newDir != n.currentDir {
		// Add current directory to history before changing
		n.history = append(n.history, n.currentDir)
		n.currentDir = newDir
		n.selectedIndex = 0
		n.selectedPaths = make(map[string]bool)
		n.statusMessage = ""
		n.viewportTop = 0
	}
}

func (n *Navigator) goBack() {
	if len(n.history) > 0 {
		// Get the last directory from history (stack behavior)
		lastIndex := len(n.history) - 1
		previousDir := n.history[lastIndex]

		// Remove it from history
		n.history = n.history[:lastIndex]

		// Navigate to it without adding current to history
		n.currentDir = previousDir
		n.selectedIndex = 0
		n.selectedPaths = make(map[string]bool)
		n.statusMessage = ""
		n.viewportTop = 0
	}
}

func (n *Navigator) canGoBack() bool {
	return len(n.history) > 0
}

func (n *Navigator) getBackDirectoryName() string {
	if len(n.history) > 0 {
		lastDir := n.history[len(n.history)-1]
		if lastDir == "/" {
			return "/"
		}
		return filepath.Base(lastDir)
	}
	return ""
}

func (n *Navigator) showHistory() {
	fmt.Print("\033[2J\033[H") // Clear screen
	fmt.Println("📚 Historial de Navegación")
	fmt.Println(strings.Repeat("─", 50))

	if len(n.history) == 0 {
		fmt.Println("📂 No hay historial disponible")
	} else {
		fmt.Printf("📁 Actual: %s\n\n", n.currentDir)
		fmt.Println("🔙 Historial (ESC para volver atrás):")

		// Show history in reverse order (most recent first)
		for i := len(n.history) - 1; i >= 0; i-- {
			dir := n.history[i]
			displayName := dir
			if dir == "/" {
				displayName = "/"
			} else {
				displayName = filepath.Base(dir)
			}

			indent := strings.Repeat("  ", len(n.history)-1-i)
			fmt.Printf("%s%d) %s\n", indent, len(n.history)-i, displayName)
			fmt.Printf("%s   %s\n", indent, dir)
		}
	}

	fmt.Print("\nPresiona cualquier tecla para continuar...")

	// Wait for any key
	oldState, _ := term.MakeRaw(int(os.Stdin.Fd()))
	os.Stdin.Read(make([]byte, 1))
	term.Restore(int(os.Stdin.Fd()), oldState)
}

func (n *Navigator) getEntries() ([]FileEntry, error) {
	entries, err := os.ReadDir(n.currentDir)
	if err != nil {
		return nil, err
	}

	var fileEntries []FileEntry

	// Add ".." entry if not in root directory
	parent := filepath.Dir(n.currentDir)
	if parent != n.currentDir {
		// Create a fake FileInfo for the parent directory
		parentInfo, _ := os.Stat(parent)
		if parentInfo != nil {
			fileEntries = append(fileEntries, FileEntry{
				Name:     "..",
				Info:     parentInfo,
				Path:     parent,
				IsHidden: false,
			})
		}
	}

	for _, e := range entries {
		name := e.Name()
		isHidden := strings.HasPrefix(name, ".")
		if !n.showAll && isHidden {
			continue
		}
		if n.config.Filters.shouldHide(filepath.Join(n.currentDir, name), name) {
			continue
		}

		info, _ := e.Info()
		fileEntries = append(fileEntries, FileEntry{
			Name:     name,
			Info:     info,
			Path:     filepath.Join(n.currentDir, name),
			IsHidden: isHidden,
		})
	}

	// Sort entries: ".." first, then directories, then alphabetically
	sort.Slice(fileEntries, func(i, j int) bool {
		// ".." always comes first
		if fileEntries[i].Name == ".." {
			return true
		}
		if fileEntries[j].Name == ".." {
			return false
		}

		// Then sort by directory vs file, then alphabetically
		if fileEntries[i].Info.IsDir() != fileEntries[j].Info.IsDir() {
			return fileEntries[i].Info.IsDir()
		}
		return strings.ToLower(fileEntries[i].Name) < strings.ToLower(fileEntries[j].Name)
	})

	return fileEntries, nil
}

func (n *Navigator) displayEntries(entries []FileEntry) {
	// Clear screen and move cursor to top
	fmt.Print("\033[2J\033[H")

	fmt.Printf("📁 %s\n", n.config.Colors.colorize(n.currentDir, ColorDir, false))
	fmt.Println(strings.Repeat("─", 60))

	// Get terminal size and calculate viewport
	_, height := getTerminalSize()
	n.viewportSize = height - 6 // Reserve space for header, status, and command line

	// Ensure selectedIndex is within bounds
	if len(entries) == 0 {
		n.selectedIndex = -1
	} else {
		if n.selectedIndex >= len(entries) {
			n.selectedIndex = len(entries) - 1
		}
		if n.selectedIndex < 0 {
			n.selectedIndex = 0
		}
	}

	// Update viewport based on selected item
	if n.selectedIndex >= 0 {
		if n.selectedIndex < n.viewportTop {
			n.viewportTop = n.selectedIndex
		} else if n.selectedIndex >= n.viewportTop+n.viewportSize {
			n.viewportTop = n.selectedIndex - n.viewportSize + 1
		}
	}

	// Ensure viewport is within bounds
	if n.viewportTop < 0 {
		n.viewportTop = 0
	}
	if n.viewportTop > len(entries)-n.viewportSize {
		n.viewportTop = len(entries) - n.viewportSize
		if n.viewportTop < 0 {
			n.viewportTop = 0
		}
	}

	// Calculate visible range
	visibleStart := n.viewportTop
	visibleEnd := n.viewportTop + n.viewportSize
	if visibleEnd > len(entries) {
		visibleEnd = len(entries)
	}

	if n.longList {
		for i := visibleStart; i < visibleEnd; i++ {
			entry := entries[i]
			mode := entry.Info.Mode()
			size := entry.Info.Size()
			modTime := entry.Info.ModTime().Format("2006-01-02 15:04")
			color := n.config.Colors.getFileColor(entry.Info)
			coloredName := n.config.Colors.colorize(entry.Name, color, entry.IsHidden)

			prefix := ""
			if entry.Name == ".." {
				prefix = "⬆️  "
			} else if entry.Info.IsDir() {
				prefix = "📁 "
			} else if mode&0111 != 0 {
				prefix = "🔧 "
			} else {
				prefix = "📄 "
			}

			// Highlight selected item
			indicator := "  "
			if i == n.selectedIndex {
				indicator = "▶ "
				if n.config.Colors.enabled {
					fmt.Printf("\033[7m") // Reverse video
				}
			}

			selectionMarker := "[ ]"
			if n.selectedPaths[entry.Path] {
				selectionMarker = "[x]"
			}
			if entry.Name == ".." {
				selectionMarker = "   "
			}

			fmt.Printf("%s%s %2d) %s%-20s %10d %s %s%s",
				indicator, selectionMarker, i+1, prefix, mode, size, modTime, coloredName,
				func() string {
					if entry.Info.IsDir() {
						return "/"
					} else {
						return ""
					}
				}())

			if i == n.selectedIndex && n.config.Colors.enabled {
				fmt.Printf("\033[0m") // Reset
			}
			fmt.Println()
		}
	} else {
		for i := visibleStart; i < visibleEnd; i++ {
			entry := entries[i]
			color := n.config.Colors.getFileColor(entry.Info)
			coloredName := n.config.Colors.colorize(entry.Name, color, entry.IsHidden)

			prefix := ""
			if entry.Name == ".." {
				prefix = "⬆️  "
			} else if entry.Info.IsDir() {
				prefix = "📁 "
			} else if entry.Info.Mode()&0111 != 0 {
				prefix = "🔧 "
			} else {
				prefix = "📄 "
			}

			// Highlight selected item
			indicator := "  "
			if i == n.selectedIndex {
				indicator = "▶ "
				if n.config.Colors.enabled {
					fmt.Printf("\033[7m") // Reverse video
				}
			}

			selectionMarker := "[ ]"
			if n.selectedPaths[entry.Path] {
				selectionMarker = "[x]"
			}
			if entry.Name == ".." {
				selectionMarker = "   "
			}

			fmt.Printf("%s%s %2d) %s%s%s",
				indicator, selectionMarker, i+1, prefix, coloredName,
				func() string {
					if entry.Info.IsDir() {
						return "/"
					} else {
						return ""
					}
				}())

			if i == n.selectedIndex && n.config.Colors.enabled {
				fmt.Printf("\033[0m") // Reset
			}
			fmt.Println()
		}
	}

	if len(entries) == 0 {
		fmt.Println("📂 Directorio vacío")
	} else {
		// Show scroll indicators if needed
		if len(entries) > n.viewportSize {
			fmt.Printf("\n")
			if n.viewportTop > 0 {
				fmt.Printf("⬆️  Hay %d elementos más arriba", n.viewportTop)
			}
			if visibleEnd < len(entries) {
				remaining := len(entries) - visibleEnd
				if n.viewportTop > 0 {
					fmt.Printf(" | ")
				}
				fmt.Printf("⬇️  Hay %d elementos más abajo", remaining)
			}
			if n.viewportTop > 0 || visibleEnd < len(entries) {
				fmt.Printf(" (Total: %d)", len(entries))
			}
		}
	}
}

func (n *Navigator) showHelp() {
	fmt.Print("\033[2J\033[H") // Clear screen
	fmt.Println("🔧 Comandos disponibles:")
	fmt.Println("  ↑/↓       - Navegar arriba/abajo (con scroll automático)")
	fmt.Println("  Enter     - Entrar a directorio o mostrar archivo")
	fmt.Println("  Espacio   - Seleccionar o deseleccionar archivo/directorio")
	fmt.Println("  <número>  - Navegar a directorio o mostrar archivo")
	fmt.Println("  ⬆️ '..'    - Selecciona '..' para ir al directorio padre")
	fmt.Println("  ESC       - Volver atrás (historial como navegador web)")
	fmt.Println("  Backspace - Directorio padre")
	fmt.Println("  d         - Borrar selección o elemento actual (con confirmación)")
	fmt.Println("  ~         - Directorio home")
	fmt.Println("  /         - Directorio raíz")
	fmt.Println("  pwd       - Mostrar directorio actual")
	fmt.Println("  l         - Alternar vista larga")
	fmt.Println("  a         - Alternar archivos ocultos")
	fmt.Println("  r         - Refrescar")
	fmt.Println("  h, help   - Mostrar esta ayuda")
	fmt.Println("  H         - Mostrar historial de navegación")
	fmt.Println("  q, quit   - Salir")
	fmt.Print("\nPresiona cualquier tecla para continuar...")

	// Wait for any key
	oldState, _ := term.MakeRaw(int(os.Stdin.Fd()))
	os.Stdin.Read(make([]byte, 1))
	term.Restore(int(os.Stdin.Fd()), oldState)
}

func (n *Navigator) showFileInfo(file FileEntry) {
	fmt.Print("\033[2J\033[H") // Clear screen

	// Show file header with clear title
	fmt.Printf("📄 ═══════════════════════════════════════════════════════════════════\n")
	fmt.Printf("   INFORMACIÓN DEL ARCHIVO\n")
	fmt.Printf("═══════════════════════════════════════════════════════════════════\n")
	fmt.Printf("📁 Directorio: %s\n", n.currentDir)
	fmt.Printf("📄 Archivo: %s\n", file.Name)
	fmt.Printf("📊 Tamaño: %d bytes\n", file.Info.Size())
	fmt.Printf("📅 Modificado: %s\n", file.Info.ModTime().Format("2006-01-02 15:04"))
	fmt.Printf("🔒 Permisos: %s\n", file.Info.Mode())

	// Try to show file preview if it's a text file and not too large
	if file.Info.Size() > 0 && file.Info.Size() < 50*1024 { // Max 50KB for preview
		fmt.Printf("\n📖 Vista previa (primeras líneas):\n")
		fmt.Printf("───────────────────────────────────────────────────────────────────\n")
		n.showFilePreview(file.Path)
	}

	fmt.Printf("\n═══════════════════════════════════════════════════════════════════\n")
	fmt.Print("Presiona cualquier tecla para continuar...")
	readKey()
}

func (n *Navigator) showFilePreview(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("❌ No se puede leer el archivo: %v\n", err)
		return
	}

	// Check if it's likely a text file by looking for null bytes
	text := string(content)
	if strings.Contains(text, "\x00") {
		fmt.Printf("🔒 Archivo binario - no se puede mostrar vista previa\n")
		return
	}

	// Show first few lines (max 15 lines or 1000 characters)
	lines := strings.Split(text, "\n")
	maxLines := 15
	maxChars := 1000
	charCount := 0

	for i, line := range lines {
		if i >= maxLines || charCount > maxChars {
			if i < len(lines)-1 {
				fmt.Printf("⋮ [%d líneas más...]\n", len(lines)-i)
			}
			break
		}

		// Truncate very long lines
		if len(line) > 80 {
			line = line[:80] + "..."
		}

		fmt.Printf("%s\n", line)
		charCount += len(line) + 1
	}
}

func readKey() (string, error) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	buffer := make([]byte, 3)
	n, err := os.Stdin.Read(buffer)
	if err != nil {
		return "", err
	}

	key := string(buffer[:n])

	// Handle special keys
	switch key {
	case "\x1b[A": // Up arrow
		return "up", nil
	case "\x1b[B": // Down arrow
		return "down", nil
	case "\x1b[C": // Right arrow
		return "right", nil
	case "\x1b[D": // Left arrow
		return "left", nil
	case "\r", "\n": // Enter
		return "enter", nil
	case "\x7f", "\b": // Backspace/Delete
		return "backspace", nil
	case "\x1b": // ESC
		return "escape", nil
	case "\x03": // Ctrl+C
		return "ctrl+c", nil
	case "q":
		return "quit", nil
	case " ":
		return "toggle_select", nil
	case "d":
		return "delete", nil
	case "h":
		return "help", nil
	case "H":
		return "history", nil
	case "l":
		return "toggle_long", nil
	case "a":
		return "toggle_hidden", nil
	case "r":
		return "refresh", nil
	case "~":
		return "home", nil
	case "/":
		return "root", nil
	default:
		// Check if it's a number
		if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
			return "number:" + key, nil
		}
		return key, nil
	}
}

func (n *Navigator) toggleSelection(entry FileEntry) {
	if entry.Name == ".." {
		n.statusMessage = "No se puede seleccionar '..'"
		return
	}

	if n.selectedPaths[entry.Path] {
		delete(n.selectedPaths, entry.Path)
		n.statusMessage = fmt.Sprintf("Deseleccionado: %s", entry.Name)
		return
	}

	n.selectedPaths[entry.Path] = true
	n.statusMessage = fmt.Sprintf("Seleccionado: %s", entry.Name)
}

func (n *Navigator) selectedCount() int {
	return len(n.selectedPaths)
}

func (n *Navigator) getDeletionTargets(entries []FileEntry) []FileEntry {
	if len(n.selectedPaths) == 0 {
		if len(entries) == 0 || n.selectedIndex < 0 || n.selectedIndex >= len(entries) {
			return nil
		}
		entry := entries[n.selectedIndex]
		if entry.Name == ".." {
			return nil
		}
		return []FileEntry{entry}
	}

	targets := make([]FileEntry, 0, len(n.selectedPaths))
	for _, entry := range entries {
		if entry.Name == ".." {
			continue
		}
		if n.selectedPaths[entry.Path] {
			targets = append(targets, entry)
		}
	}
	return targets
}

func (n *Navigator) confirmDeletion(targets []FileEntry) bool {
	fmt.Print("\033[2J\033[H")
	if len(targets) == 1 {
		fmt.Printf("Confirmar borrado de '%s'?\n", targets[0].Name)
	} else {
		fmt.Printf("Confirmar borrado de %d elementos?\n", len(targets))
		for _, target := range targets {
			fmt.Printf("  - %s\n", target.Name)
		}
	}
	fmt.Print("Escribe 's' para confirmar: ")

	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	answer = strings.TrimSpace(strings.ToLower(answer))
	return answer == "s" || answer == "si" || answer == "sí" || answer == "y" || answer == "yes"
}

func (n *Navigator) deleteEntries(entries []FileEntry) {
	targets := n.getDeletionTargets(entries)
	if len(targets) == 0 {
		n.statusMessage = "No hay elementos válidos para borrar"
		return
	}

	if !n.confirmDeletion(targets) {
		n.statusMessage = "Borrado cancelado"
		return
	}

	for _, target := range targets {
		if err := os.RemoveAll(target.Path); err != nil {
			n.statusMessage = fmt.Sprintf("Error borrando %s: %v", target.Name, err)
			return
		}
	}

	n.selectedPaths = make(map[string]bool)
	if len(targets) == 1 {
		n.statusMessage = fmt.Sprintf("Borrado: %s", targets[0].Name)
	} else {
		n.statusMessage = fmt.Sprintf("Borrados %d elementos", len(targets))
	}
}

func (n *Navigator) navigate() error {
	for {
		entries, err := n.getEntries()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		n.displayEntries(entries)

		// Show status line
		fmt.Printf("\n🎮 Use ↑/↓ para navegar, Espacio para marcar, Enter para abrir, 'd' para borrar, ESC para volver, 'h' para ayuda, 'q' para salir")
		if len(entries) > 0 {
			selected := entries[n.selectedIndex]
			fmt.Printf("\n📍 Seleccionado: %s", selected.Name)
			if selected.Name == ".." {
				fmt.Print(" (directorio padre)")
			} else if selected.Info.IsDir() {
				fmt.Print(" (directorio)")
			} else {
				fmt.Printf(" (%d bytes)", selected.Info.Size())
			}
		}
		if n.selectedCount() > 0 {
			fmt.Printf("\n✅ Seleccionados: %d", n.selectedCount())
		}
		if n.statusMessage != "" {
			fmt.Printf("\nℹ️  %s", n.statusMessage)
		}

		// Show back navigation info if history exists
		if n.canGoBack() {
			prevDirName := n.getBackDirectoryName()
			historyCount := len(n.history)
			if historyCount == 1 {
				fmt.Printf("\n🔙 ESC: Volver a '%s'", prevDirName)
			} else {
				fmt.Printf("\n🔙 ESC: Volver a '%s' (%d en historial)", prevDirName, historyCount)
			}
		}

		key, err := readKey()
		if err != nil {
			fmt.Printf("Error leyendo tecla: %v\n", err)
			continue
		}

		switch key {
		case "quit", "ctrl+c":
			fmt.Print("\033[2J\033[H") // Clear screen
			fmt.Println("¡Hasta luego!")
			return nil
		case "help":
			n.showHelp()
		case "history":
			n.showHistory()
		case "up":
			if n.selectedIndex > 0 {
				n.selectedIndex--
			}
		case "down":
			if len(entries) > 0 && n.selectedIndex < len(entries)-1 {
				n.selectedIndex++
			}
		case "toggle_select":
			if len(entries) > 0 {
				n.toggleSelection(entries[n.selectedIndex])
			}
		case "enter":
			if len(entries) > 0 {
				selected := entries[n.selectedIndex]
				if selected.Name == ".." {
					// Navigate to parent directory
					n.changeDirectory(selected.Path)
				} else if selected.Info.IsDir() {
					n.changeDirectory(selected.Path)
				} else {
					n.showFileInfo(selected)
				}
			}
		case "delete":
			n.deleteEntries(entries)
		case "backspace":
			parent := filepath.Dir(n.currentDir)
			if parent != n.currentDir {
				n.changeDirectory(parent)
			}
		case "escape":
			n.goBack()
		case "home":
			if home, err := os.UserHomeDir(); err == nil {
				n.changeDirectory(home)
			}
		case "root":
			n.changeDirectory("/")
		case "toggle_long":
			n.longList = !n.longList
		case "toggle_hidden":
			n.showAll = !n.showAll
			n.selectedPaths = make(map[string]bool)
			n.selectedIndex = 0 // Reset selection as entries may change
		case "refresh":
			// Just continue to refresh
		default:
			// Handle number selection
			if strings.HasPrefix(key, "number:") {
				numStr := strings.TrimPrefix(key, "number:")
				if num, err := strconv.Atoi(numStr); err == nil && num > 0 && num <= len(entries) {
					selected := entries[num-1]
					n.selectedIndex = num - 1
					if selected.Name == ".." {
						// Navigate to parent directory
						n.changeDirectory(selected.Path)
					} else if selected.Info.IsDir() {
						n.changeDirectory(selected.Path)
					}
				}
			}
		}
	}
}

func listDir(dir string, showAll bool, recursive bool, filters *Filters, colors *Colors, prefix string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		isHidden := strings.HasPrefix(name, ".")
		if !showAll && isHidden {
			continue
		}
		if filters.shouldHide(filepath.Join(dir, name), name) {
			continue
		}
		info, _ := e.Info()
		mode := info.Mode()
		size := info.Size()
		modTime := info.ModTime().Format("2006-01-02 15:04")

		// Get the appropriate color for the file
		color := colors.getFileColor(info)
		coloredName := colors.colorize(name, color, isHidden)

		fmt.Printf("%s%-20s %10d %s %s\n", prefix, mode, size, modTime, coloredName)
		if recursive && e.IsDir() {
			listDir(filepath.Join(dir, name), showAll, recursive, filters, colors, prefix+"  ")
		}
	}
	return nil
}

func main() {
	conf, _ := loadConfig()

	// Parse command line flags
	showAll := flag.Bool("a", strings.Contains(conf.DefaultArgs, "a"), "include hidden files")
	longList := flag.Bool("l", strings.Contains(conf.DefaultArgs, "l"), "use a long listing format")
	recursive := flag.Bool("R", strings.Contains(conf.DefaultArgs, "R"), "list subdirectories recursively")
	interactive := flag.Bool("i", conf.InteractiveMode, "interactive mode for navigation")
	colorFlag := flag.Bool("color", conf.Colors.enabled, "colorize output")
	noColorFlag := flag.Bool("no-color", false, "disable colorized output")
	flag.Parse()

	// Handle color flags
	if *noColorFlag {
		conf.Colors.enabled = false
	} else if *colorFlag {
		conf.Colors.enabled = true
	}

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}

	// Interactive mode
	if *interactive {
		fmt.Println("🚀 Modo Interactivo de lsex")
		fmt.Println("Usa ↑/↓ o números para navegar, Espacio para marcar, Enter para abrir, 'd' para borrar, 'h' para ayuda, 'q' para salir")

		navigator := NewNavigator(dir, conf, *showAll, *longList)
		if err := navigator.navigate(); err != nil {
			fmt.Fprintf(os.Stderr, "Error en modo interactivo: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Standard listing mode (original functionality)
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *longList {
		listDir(dir, *showAll, *recursive, conf.Filters, conf.Colors, "")
	} else {
		for _, e := range entries {
			name := e.Name()
			isHidden := strings.HasPrefix(name, ".")
			if !*showAll && isHidden {
				continue
			}
			if conf.Filters.shouldHide(filepath.Join(dir, name), name) {
				continue
			}

			// Apply colors for simple listing
			info, _ := e.Info()
			color := conf.Colors.getFileColor(info)
			coloredName := conf.Colors.colorize(name, color, isHidden)
			fmt.Println(coloredName)
		}
	}
}
