# TECHFLOW SUITE PRO v7.0 (GO EDITION) - MASTER CONTEXT & DIRECTIVES

## 1. RESUMEN DEL PROYECTO
- **Nombre**: TechFlow Suite Pro v7.0 (Edición Nativa Go)
- **Autor / Arquitectura**: Luis Fernando García Enciso (Soluciones IT)
- **Ruta Oficial de Trabajo**: `C:\TechFlow_Go`
- **Punto de Entrada**: `cmd\techflow\main.go`
- **Binario Final**: `TechFlow_Pro.exe`
- **Submódulos / Paquetes**:
  - `pkg\core`: Banner, pantalla limpia por Win32 API, auto-elevación UAC, lector de teclado y startup checks.
  - `pkg\apps`: Gestor Winget/Choco, catálogo 22 categorías, kit post-formato y perfiles predefinidos.
  - `pkg\backup`: Motor multihilo Robocopy, detección de unidades USB y restauración dinámica a `C:\Users`.
  - `pkg\maintenance`: Limpieza temporales, WinSxS ResetBase, DiskPart simplificado, Auto-Flow y MassGrave.
  - `pkg\hardware`: Sensores térmicos ACPI, salud batería, clave BIOS OA3x, drivers DISM/pnputil y generador contraseñas.
  - `pkg\devtools`: Sysinternals Kit (11 herramientas oficiales descargadas en caliente).
  - `pkg\media`: Downloader yt-dlp con modo DJ por marcas de tiempo, selector de calidad y modo nocturno.

## 2. REGLAS ESTRICTAS PARA ASISTENTES IA (GEMINI, CLAUDE, GPT)
1. **PARIDAD 1:1 SIN TRUNCAMIENTO**: Jamás sustituir funciones Go por comentarios tipo `// [resto del código...]`. Todo script o paquete debe entregarse completo.
2. **AISLAMIENTO DE PROYECTO**: La suite Go reside exclusivamente en `C:\TechFlow_Go`. No mezclar con `C:\TechFlowSuite` ni `C:\TechFlow_Suite_Pro_v6`.
3. **LIMPIEZA DE PANTALLA PURA**: Toda llamada a menú debe invocar `core.ShowBanner()` que ejecuta `cls` atado a los descriptores estándar de Windows para evitar duplicados.
4. **BLINDAJE DE ENTRADA**: La lectura en consola debe exigir confirmación con ENTER mediante `core.ReadMenuOption()` para prevenir saltos accidentales de teclas.
