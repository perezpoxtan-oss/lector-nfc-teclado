// Package inicio enciende o apaga «Iniciar con el sistema» para la persona que
// usa la computadora (no pide permisos de administrador):
//
//	Windows: valor «LectorNFCTeclado» en HKCU\Software\Microsoft\Windows\CurrentVersion\Run
//	Mac:     ~/Library/LaunchAgents/io.github.lectornfcteclado.plist
package inicio

// Nombre del valor (Windows) y etiqueta del LaunchAgent (Mac).
const (
	NombreWindows = "LectorNFCTeclado"
	EtiquetaMac   = "io.github.lectornfcteclado"
)

// Activo indica si está encendido.
func Activo() bool { return activo() }

// Activar lo enciende para el ejecutable indicado.
func Activar(exe string) error { return activar(exe) }

// Desactivar lo apaga.
func Desactivar() error { return desactivar() }
