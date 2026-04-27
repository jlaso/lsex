# Prueba del Modo Interactivo con Teclas de Dirección

## ¿Cómo probarlo?

1. **Ejecutar el modo interactivo:**
   ```bash
   ./lsex -i
   ```

2. **Controles disponibles:**
   - **↑/↓**: Navegar por los elementos de la lista
   - **Enter**: Seleccionar el elemento resaltado
   - **Espacio**: Seleccionar o deseleccionar el elemento resaltado
   - **d**: Borrar los elementos seleccionados o el elemento actual, siempre con confirmación
   - **Backspace**: Ir al directorio padre
   - **h**: Mostrar ayuda completa
   - **l**: Alternar vista larga/simple
   - **a**: Mostrar/ocultar archivos ocultos
   - **r**: Refrescar la vista
   - **q**: Salir

3. **Funciones adicionales:**
   - **~**: Ir al directorio home
   - **/**: Ir al directorio raíz
   - **ESC**: Volver al directorio anterior (como `cd -` en bash)
   - **1-9**: Saltar directamente a un elemento numerado

## Funciones de Scroll Avanzadas:

### **Navegación en listas largas:**
- **Viewport inteligente**: Solo muestra los elementos que caben en la pantalla
- **Scroll automático**: Al navegar con ↑/↓, la vista se desplaza automáticamente
- **Indicadores de posición**: Muestra cuántos elementos hay fuera de vista:
  ```
  ⬆️ Hay 5 elementos más arriba | ⬇️ Hay 15 elementos más abajo (Total: 32)
  ```

### **Detección de terminal:**
- **Tamaño adaptativo**: Se ajusta automáticamente al tamaño de tu terminal
- **Responsive**: Funciona bien en terminales de diferentes tamaños

## Navegación con Historial (como Navegador Web):

### **Funcionalidad ESC (botón BACK del navegador):**
- **Historial completo**: Mantiene una pila completa de directorios visitados
- **Navegación hacia atrás**: ESC te lleva al directorio anterior en el historial
- **Comportamiento de pila**: Cada ESC te lleva un paso atrás en tu navegación
- **Indicador visual con contador**: Muestra el directorio de retorno y cuántos hay en historial:
  ```
  🔙 ESC: Volver a 'downloads' (3 en historial)
  ```

### **Visualización del Historial:**
- **Comando 'H'**: Muestra todo el historial de navegación
- **Vista estructurada**: Lista todos los directorios visitados en orden
- **Información completa**: Muestra tanto nombres como rutas completas

### **Diferencias importantes:**
- **Backspace**: Va al directorio padre (un nivel arriba en la jerarquía)
- **ESC**: Va al directorio anterior en el historial (como botón "Atrás" del navegador)
- **Comando H**: Muestra el historial completo de navegación

### **Ejemplo de navegación:**
```
1. Inicio: /home/user/documents
2. Navegar a: /home/user/downloads (historial: [documents])
3. Navegar a: /home/user/pictures (historial: [documents, downloads])
4. Navegar a: /home/user/music (historial: [documents, downloads, pictures])
5. ESC → Volver a pictures (historial: [documents, downloads])
6. ESC → Volver a downloads (historial: [documents])
7. ESC → Volver a documents (historial: [])
```

### **Comando H - Visualización del Historial:**
```
📚 Historial de Navegación
──────────────────────────────────────────────────
📁 Actual: /home/user/music

🔙 Historial (ESC para volver atrás):
3) pictures
   /home/user/pictures
  2) downloads
     /home/user/downloads
    1) documents
       /home/user/documents
```

## Vista de Archivos Mejorada:

### **Nueva funcionalidad al presionar ENTER en un archivo:**
- **Información completa del archivo**: Directorio, nombre, tamaño, fecha de modificación y permisos
- **Vista previa inteligente**: Muestra las primeras líneas del archivo (si es texto)
- **Detección automática**: Distingue entre archivos de texto y binarios
- **Limitaciones inteligentes**: Solo muestra archivos menores a 50KB y máximo 15 líneas
- **Formato claro**: Header con información del archivo y separadores visuales

### **Ejemplo de vista de archivo:**
```
📄 ═══════════════════════════════════════════════════════════════════
   INFORMACIÓN DEL ARCHIVO
═══════════════════════════════════════════════════════════════════
📁 Directorio: /Users/usuario/projects/MIOS/lsex
📄 Archivo: main.go
📊 Tamaño: 21508 bytes
📅 Modificado: 2025-11-10 20:15
🔒 Permisos: -rw-r--r--

📖 Vista previa (primeras líneas):
───────────────────────────────────────────────────────────────────
package main

import (
    "flag"
    "fmt"
    "os"
    ...
)
⋮ [810 líneas más...]
═══════════════════════════════════════════════════════════════════
```

## Configuración por Defecto (.lsex.ini):

### **Modo interactivo configurable:**
```ini
[global]
# Opciones por defecto para lsex (por ejemplo 'la' para -l -a)
default_args = la

# Activar modo interactivo por defecto (true/false)
interactive = true
```

### **Comportamiento:**
- Si `interactive = true`, lsex iniciará en modo interactivo por defecto
- Puedes seguir usando la flag `-i` para forzar el modo interactivo
- Si no existe el archivo de configuración, se usa modo normal por defecto

## Características nuevas:

- **Navegación visual**: El elemento seleccionado aparece con `▶` y resaltado
- **Entrada '..' automática**: Aparece al principio de la lista para navegar al directorio padre
- **Indicador visual especial**: `⬆️` para la entrada '..' (directorio padre)
- **Scroll inteligente**: Para listas largas, solo muestra elementos visibles y scroll automático
- **Indicadores de scroll**: Muestra cuántos elementos hay arriba/abajo cuando hay scroll
- **Tecla ESC**: Sistema de historial completo como navegador web (botón BACK)
- **Comando 'H'**: Visualización completa del historial de navegación
- **Vista de archivo mejorada**: Al seleccionar un archivo se muestra información detallada con vista previa
- **Información en tiempo real**: Se muestra información del archivo/directorio seleccionado
- **Pantalla limpia**: La interfaz se actualiza limpiando la pantalla
- **Vista de archivo mejorada**: Al seleccionar un archivo muestra información detallada con vista previa del contenido
