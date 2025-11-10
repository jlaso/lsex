#!/bin/bash

# Instalador de lsex
# Uso: curl -sSL https://raw.githubusercontent.com/jlaso/lsex/main/install.sh | bash

set -e

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Función para logging
log() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

# Detectar OS y arquitectura
detect_platform() {
    OS=$(uname -s)
    ARCH=$(uname -m)
    
    case $OS in
        Linux*)
            PLATFORM="linux"
            ;;
        Darwin*)
            PLATFORM="darwin"
            ;;
        MINGW64*|MSYS*|CYGWIN*)
            PLATFORM="windows"
            EXT=".exe"
            ;;
        *)
            error "OS no soportado: $OS"
            exit 1
            ;;
    esac
    
    case $ARCH in
        x86_64|amd64)
            ARCH="amd64"
            ;;
        arm64|aarch64)
            ARCH="arm64"
            ;;
        *)
            error "Arquitectura no soportada: $ARCH"
            exit 1
            ;;
    esac
}

# Obtener la última versión
get_latest_version() {
    log "Obteniendo la última versión..."
    LATEST_VERSION=$(curl -s https://api.github.com/repos/jlaso/lsex/releases/latest | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    
    if [ -z "$LATEST_VERSION" ]; then
        error "No se pudo obtener la última versión"
        exit 1
    fi
    
    log "Última versión encontrada: $LATEST_VERSION"
}

# Descargar e instalar
install_lsex() {
    BINARY_NAME="lsex-${PLATFORM}-${ARCH}${EXT:-}"
    DOWNLOAD_URL="https://github.com/jlaso/lsex/releases/download/${LATEST_VERSION}/${BINARY_NAME}"
    
    log "Descargando $BINARY_NAME..."
    
    # Crear directorio temporal
    TEMP_DIR=$(mktemp -d)
    cd "$TEMP_DIR"
    
    # Descargar el binario
    curl -L "$DOWNLOAD_URL" -o "lsex${EXT:-}"
    
    if [ ! -f "lsex${EXT:-}" ]; then
        error "Error al descargar el binario"
        exit 1
    fi
    
    # Hacer ejecutable
    chmod +x "lsex${EXT:-}"
    
    # Determinar directorio de instalación
    if [ -w "/usr/local/bin" ]; then
        INSTALL_DIR="/usr/local/bin"
    elif [ -w "$HOME/.local/bin" ]; then
        INSTALL_DIR="$HOME/.local/bin"
        mkdir -p "$INSTALL_DIR"
    else
        INSTALL_DIR="$HOME/bin"
        mkdir -p "$INSTALL_DIR"
    fi
    
    # Copiar el binario
    cp "lsex${EXT:-}" "$INSTALL_DIR/lsex${EXT:-}"
    
    success "lsex instalado en $INSTALL_DIR/lsex${EXT:-}"
    
    # Limpiar
    cd /
    rm -rf "$TEMP_DIR"
    
    # Verificar instalación
    if command -v lsex >/dev/null 2>&1; then
        success "lsex está listo para usar!"
        log "Prueba: lsex -i"
    else
        warn "lsex instalado pero no está en PATH"
        warn "Añade $INSTALL_DIR a tu PATH o usa: $INSTALL_DIR/lsex${EXT:-}"
    fi
}

# Script principal
main() {
    log "🚀 Instalador de lsex - Interactive File Explorer"
    log "================================================"
    
    # Verificar dependencias
    if ! command -v curl >/dev/null 2>&1; then
        error "curl es requerido pero no está instalado"
        exit 1
    fi
    
    detect_platform
    log "Plataforma detectada: $PLATFORM-$ARCH"
    
    get_latest_version
    install_lsex
    
    log ""
    success "🎉 ¡Instalación completada!"
    log "Documentación: https://github.com/jlaso/lsex"
    log "Para comenzar: lsex -i"
}

# Ejecutar si es llamado directamente
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi