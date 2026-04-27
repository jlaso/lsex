# Changelog

Todos los cambios notables de este proyecto serán documentados en este archivo.

El formato está basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.0.0/),
y este proyecto adhiere a [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-11-10

### Añadido
- ✨ Modo interactivo con navegación por flechas y teclas vim
- 🎨 Colorización por tipo de archivo (directorios, ejecutables, enlaces, etc.)
- 📖 Vista previa de archivos de texto con información detallada
- 🔙 Sistema de historial de navegación estilo navegador web
- ⚙️ Configuración completa via archivo `~/.lsex.ini`
- 📊 Scroll inteligente para listas largas de archivos
- 🔢 Selección directa por números (1-9)
- 📁 Entrada automática ".." para navegación al directorio padre
- 🎯 Filtros personalizados (nombre, glob, regex)
- 🏠 Navegación rápida (home, raíz, directorio padre)
- 📋 Comando 'H' para visualizar historial completo
- 🔄 Comando 'r' para refrescar vista
- 👀 Alternancia de vista larga ('l') y archivos ocultos ('a')
- ❓ Sistema de ayuda integrado ('h' o 'help')

### Características técnicas
- 🔧 Compatibilidad completa con opciones de `ls` (-l, -a, -R)
- 🎛️ Modo interactivo configurable por defecto
- 🖥️ Detección automática de terminal para colores
- 📝 Soporte para archivos de configuración INI
- 🔒 Manejo seguro de archivos binarios y grandes
- 🚀 Rendimiento optimizado para directorios grandes

### Comandos disponibles en modo interactivo
- `↑/↓` o `j/k`: Navegación vertical
- `Enter`: Seleccionar directorio o ver archivo
- `1-9`: Selección directa por número
- `ESC`: Volver atrás en el historial
- `Backspace`: Directorio padre
- `~`: Ir al directorio home  
- `/`: Ir al directorio raíz
- `h`, `help`: Mostrar ayuda
- `H`: Mostrar historial de navegación
- `l`: Alternar vista larga
- `a`: Alternar archivos ocultos
- `r`: Refrescar vista
- `q`, `quit`: Salir

## [Unreleased]

### Añadido
- Selección múltiple en modo interactivo con `Espacio`
- Borrado con `d` de la selección actual o del elemento bajo el cursor
- Confirmación obligatoria antes de borrar archivos o directorios

### Planificado
- 🔍 Búsqueda integrada de archivos
- 📊 Más opciones de ordenamiento
- 🎨 Temas de colores personalizables
- 📋 Integración con portapapeles
- 🔄 Auto-refresco de directorios
- 📁 Marcadores/favoritos de directorios
