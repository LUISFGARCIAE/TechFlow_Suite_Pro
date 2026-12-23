# Historial de Cambios - TechFlow Suite Pro
## [v8.0.0] - 2026-12-22

Mejora en MassGrave, y update a drivers mediante winget windows.

---


## [v7.8.1] - 2026-12-22

## TechFlow Suite Pro v7.8.1 (Go Edition)

Actualización de estabilidad, compatibilidad visual en Windows 11 26H2 / consolas heredadas, seguridad automática y diagnóstico de controladores.

### Correcciones y Mejoras
* **Renderizado ANSI en Consola (pkg/core/console_windows.go)**: Se habilitó la bandera ENABLE_VIRTUAL_TERMINAL_PROCESSING (SetConsoleMode) al arrancar, eliminando los códigos de escape crudos (←[32m) en conhost.exe y Windows 11 26H2.
* **Exclusión Automática en Windows Defender (pkg/core/startup.go)**: RunStartupSequence() registra automáticamente la carpeta y el ejecutable TechFlow_Pro.exe en las exclusiones de Defender cuando se ejecuta con privilegios de Administrador.
* **Auto-Updater Inteligente en Español (pkg/core/updater.go)**: Se integró CheckForUpdates() al inicio para consultar el último release en GitHub y mostrar todo el progreso de descarga, reemplazo y reinicio en español.
* **Actualizar Drivers desde Windows (pkg/hardware/drivers.go)**: Se añadió la opción [6] ACTUALIZAR DRIVERS (WIN) dentro de Gestión de Drivers para ejecutar pnputil /scan-devices y abrir Windows Update directamente.
* **Reinicio Desacoplado en Auto-Updater (pkg/core/updater.go)**: Se desacopló el lanzamiento de la nueva instancia mediante consola independiente (CREATE_NEW_CONSOLE), asegurando cierre limpio y reapertura inmediata tras actualizar.

---
