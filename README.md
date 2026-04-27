# 🚀 lsex - Interactive File Explorer

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)
[![Release](https://img.shields.io/github/v/release/jlaso/lsex?style=for-the-badge)](https://github.com/jlaso/lsex/releases)

Un explorador de archivos interactivo moderno escrito en Go que combina la potencia de `ls` con navegación interactiva estilo navegador web.

## ✨ Características Principales

### 🎮 Modo Interactivo
- **Navegación con flechas** - Usa ↑/↓ o teclas vim (j/k)
- **Selección por números** - Presiona 1-9 para selección rápida
- **Vista previa de archivos** - Muestra contenido de archivos de texto
- **Historial de navegación** - Como un navegador web con botón "Atrás"

### 🎨 Visualización Avanzada
- **Colores por tipo de archivo** - Directorios, ejecutables, enlaces, etc.
- **Scroll inteligente** - Manejo automático de listas largas
- **Iconos descriptivos** - Representación visual clara de tipos de archivo
- **Vista detallada** - Información completa de permisos, tamaño y fechas

### 🔧 Configuración Flexible
- **Filtros personalizados** - Oculta archivos por nombre, glob o regex
- **Opciones por defecto** - Configura el comportamiento preferido
- **Modo interactivo configurable** - Inicia automáticamente en modo interactivo

## 📦 Instalación

### Desde Go (recomendado)
```bash
go install github.com/jlaso/lsex@latest
```

### Desde código fuente
```bash
git clone https://github.com/jlaso/lsex.git
cd lsex
go build
```

### Binarios pre-compilados
Descarga desde [releases](https://github.com/jlaso/lsex/releases)

## 🎯 Uso Rápido

### Modo básico (compatible con ls)
```bash
# Listado simple
lsex

# Vista larga con archivos ocultos
lsex -la

# Listado recursivo
lsex -R
```

### Modo interactivo
```bash
# Iniciar modo interactivo
lsex -i

# El modo interactivo también se puede configurar por defecto
```

## ⌨️ Controles del Modo Interactivo

| Tecla | Acción |
|-------|--------|
| `↑/↓` o `j/k` | Navegar arriba/abajo |
| `Enter` | Entrar a directorio o ver archivo |
| `Espacio` | Seleccionar o deseleccionar archivo/directorio |
| `1-9` | Selección directa por número |
| `d` | Borrar la selección o el elemento actual, con confirmación |
| `ESC` | Volver atrás (historial) |
| `Backspace` | Directorio padre |
| `~` | Ir al directorio home |
| `/` | Ir al directorio raíz |
| `h` o `help` | Mostrar ayuda |
| `H` | Mostrar historial de navegación |
| `l` | Alternar vista larga |
| `a` | Alternar archivos ocultos |
| `r` | Refrescar vista |
| `q` | Salir |

## ⚙️ Configuración

### Archivo de configuración `~/.lsex.ini`

```ini
[global]
# Opciones por defecto (ejemplo: 'la' para -l -a)
default_args = la

# Activar modo interactivo por defecto
interactive = true

[hide]
# Ocultar por nombre exacto
name1 = .DS_Store
name2 = Thumbs.db

# Ocultar por patrón glob
glob1 = *.tmp
glob2 = *.log
glob3 = node_modules

# Ocultar por regex (ruta relativa)
regex1 = ^\.git/
regex2 = /build/
```

## 🎨 Vista Previa de Archivos

Cuando seleccionas un archivo, `lsex` muestra:

```
📄 ═══════════════════════════════════════════════════════════════════
   INFORMACIÓN DEL ARCHIVO
═══════════════════════════════════════════════════════════════════
📁 Directorio: /home/user/project
📄 Archivo: main.go
📊 Tamaño: 2.1 KB
📅 Modificado: 2025-11-10 20:15
🔒 Permisos: -rw-r--r--

📖 Vista previa (primeras líneas):
───────────────────────────────────────────────────────────────────
package main

import (
    "fmt"
    "os"
)

func main() {
    fmt.Println("Hello, World!")
}
═══════════════════════════════════════════════════════════════════
```

## 🌐 Historial de Navegación

Funciona como un navegador web:
- **ESC** te lleva al directorio anterior visitado
- **Comando H** muestra todo el historial
- **Pila completa** de directorios visitados

## 🔄 Migración desde `ls`

`lsex` es compatible con las opciones más comunes de `ls`:

| `ls` | `lsex` | Descripción |
|------|--------|-------------|
| `ls -l` | `lsex -l` | Vista larga |
| `ls -a` | `lsex -a` | Incluir archivos ocultos |
| `ls -la` | `lsex -la` | Combinación |
| `ls -R` | `lsex -R` | Recursivo |
| - | `lsex -i` | Modo interactivo |

## 🚧 Desarrollo

### Requisitos
- Go 1.21 o superior
- Terminal con soporte ANSI

### Ejecutar desde código
```bash
git clone https://github.com/jlaso/lsex.git
cd lsex
go run . -i
```

### Ejecutar tests
```bash
go test ./...
```

## 🤝 Contribuir

¡Las contribuciones son bienvenidas! Por favor:

1. Haz fork del proyecto
2. Crea una rama para tu feature (`git checkout -b feature/awesome-feature`)
3. Commit tus cambios (`git commit -m 'Add awesome feature'`)
4. Push a la rama (`git push origin feature/awesome-feature`)
5. Abre un Pull Request

## 📄 Licencia

Este proyecto está bajo la Licencia MIT. Ver el archivo [LICENSE](LICENSE) para más detalles.

## 🙏 Agradecimientos

- Inspirado en herramientas como `ls`, `exa`, `lsd`, y `ranger`
- Gracias a la comunidad de Go por las excelentes librerías
