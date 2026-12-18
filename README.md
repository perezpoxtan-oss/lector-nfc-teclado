# Lector NFC a teclado

[Español](#español) · [English](#english)

**Descargas / Downloads:** [Releases](https://github.com/perezpoxtan-oss/lector-nfc-teclado/releases)

**Firma de código / Code signing:** Free code signing provided by [SignPath.io](https://signpath.io), certificate by [SignPath Foundation](https://signpath.org) (Windows `.exe`, once approved — see [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md)).

---

## Español

**Lector NFC a teclado** es un programa pequeño para **Windows** y **Mac** que lee el número de serie (UID) de las tarjetas, llaveros y etiquetas NFC que acercas a un **lector NFC USB** y lo **escribe donde esté el cursor, seguido de Enter**, como si lo hubieras tecleado. Sirve para usar lectores NFC de tarjetas inteligentes (PC/SC) con cualquier programa o página web que espere un lector «tipo teclado».

- Vive como ícono junto al reloj (Windows) o en la barra de menú (Mac).
- **Sin red:** no usa internet, no abre puertos, no tiene telemetría ni actualizaciones automáticas.
- Código abierto, licencia [MIT](LICENSE). Política de firma de código: [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md).

### Por qué hace falta

La mayoría de los lectores NFC USB de 13.56 MHz (por ejemplo **ACS ACR1252U**) son lectores de **tarjetas inteligentes PC/SC**: no emulan teclado, así que un navegador o un programa común no puede leerlos. Este programa vigila los lectores PC/SC, pide el UID de cada tarjeta (APDU `FF CA 00 00 00`, «Get Data» de PC/SC parte 3) y lo teclea.

### Lectores y tarjetas compatibles

| Funciona | No aplica |
|---|---|
| Lectores NFC USB de **13.56 MHz** con controlador PC/SC (CCID): **ACS** ACR1252U, ACR122U, ACR1255U-J1 (USB); **Identiv** uTrust 3700 F, CLOUD 3700 F; **HID Omnikey** 5022, 5422 y parecidos. | Lectores de **125 kHz** (tarjetas de proximidad «gruesas»): ya escriben como teclado y no necesitan este programa. |
| Tarjetas ISO 14443 A/B: **MIFARE** Classic, Ultralight, DESFire, **NTAG**; en muchos lectores también FeliCa e ISO 15693. | Lectores que solo funcionan por Bluetooth con una app de celular. |

Se ignora la ranura **SAM** de lectores como el ACR1252U (no es de tarjetas).

### Instalación en Windows (10 u 11)

1. Descarga `lector-nfc-teclado-windows.exe` de la página **Releases** de este repositorio.
2. Guárdalo en una carpeta fija (por ejemplo **Documentos**) y ábrelo con doble clic. No necesita instalarse ni permisos de administrador.
3. Si Windows muestra **«Windows protegió su PC»**, toca **Más información → Ejecutar de todas formas** (aparece con programas nuevos que todavía no tienen reputación).
4. Busca el ícono de ondas junto al reloj (o en la flecha **^**). Su menú dice **Lector listo:** y el nombre de tu lector.

Si el antivirus de tu organización lo bloquea, pide a tu equipo de seguridad una excepción por la **huella SHA-256** del archivo (la publica cada release en `SHA256SUMS.txt`) o, en las versiones firmadas, por el certificado del editor.

### Instalación en Mac (macOS 11 o más nuevo, Intel y Apple Silicon)

1. Descarga `lector-nfc-teclado-mac.dmg` (o el `.zip`) de **Releases**.
2. Arrastra **Lector NFC a teclado** a **Aplicaciones** (necesario para «Iniciar con el sistema»).
3. La primera vez ábrela con **clic derecho → Abrir**. En macOS 15 o más nuevo: **Ajustes del Sistema → Privacidad y seguridad → Abrir de todos modos**.
4. Da el permiso de **Accesibilidad** (Ajustes del Sistema → Privacidad y seguridad → Accesibilidad): sin él, macOS no deja escribir.

### Uso

1. Haz clic en el campo donde quieres el número (Bloc de notas, una hoja de cálculo, un formulario web…).
2. Acerca la tarjeta al lector: aparece el número (por ejemplo `04A23B1C5D8000`) y se oprime **Enter**.

Cada tarjeta se escribe **una vez** por cada vez que se acerca; una tarjeta que ya estaba en el lector al abrir el programa no se escribe hasta retirarla.

Menú del ícono: estado del lector, **Formato del número** (hexadecimal —predeterminado—, decimal o bytes invertidos), **Al terminar, teclear** (Enter, Tab o nada), **Pausar**, **Iniciar con el sistema** (viene **apagado**; se enciende aquí), **Abrir carpeta del registro**, **Acerca de** y **Salir**.

### Configuración (`config.json`)

```json
{ "formato": "hex", "sufijo": "enter", "ignorar_lectores": ["SAM"] }
```

Se busca en la carpeta del usuario (Windows `%APPDATA%\LectorNFCTeclado\config.json`, Mac `~/Library/Application Support/LectorNFCTeclado/config.json`) y, si ahí no hay, junto al ejecutable (para repartir una configuración inicial). `formato`: `hex`, `decimal` o `invertido`. `sufijo`: `enter`, `tab` o `nada`.

### Privacidad

- **No usa la red.** Ningún archivo del programa importa paquetes de red (lo comprueba la prueba `TestSinRed`). No abre puertos, no envía datos y no busca actualizaciones.
- Solo lee el número de serie de la tarjeta y lo teclea en tu computadora. No lee el contenido de las tarjetas.
- El registro (Windows `%LOCALAPPDATA%\LectorNFCTeclado\registro.log`, Mac `~/Library/Logs/LectorNFCTeclado/registro.log`, máximo 512 KB + uno anterior) guarda la hora, el lector y lo que pasó; del número de la tarjeta **solo los últimos 4 caracteres** (`…8000`). Prueba `TestElRegistroNoAnotaElUIDCompleto`.
- «Iniciar con el sistema» solo se activa si lo marcas (Windows: valor `LectorNFCTeclado` en `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`; Mac: `~/Library/LaunchAgents/io.github.lectornfcteclado.plist`).

### Desinstalar

Menú → desmarca **Iniciar con el sistema** → **Salir**. Borra el `.exe` (Windows) o la app de **Aplicaciones** (Mac). Opcional: borra las carpetas `LectorNFCTeclado` de configuración y registro.

### Límites conocidos

- Windows no deja escribir en programas abiertos **como administrador** ni con la pantalla bloqueada.
- Mac: con firma ad hoc, cada versión nueva puede pedir otra vez el permiso de Accesibilidad.
- Escribe en la ventana que tenga el foco, como cualquier lector tipo teclado.

### Dependencias (código abierto, fijadas en `go.sum`)

| Módulo | Para qué | Licencia |
|---|---|---|
| `github.com/ebfe/scard` | PC/SC (`winscard.dll` en Windows, `PCSC.framework` en Mac) | BSD-2-Clause |
| `fyne.io/systray` | Ícono y menú de la bandeja / barra de menú | Apache-2.0 |
| `golang.org/x/sys` | Registro de Windows y candado de una sola copia | BSD-3-Clause |
| `github.com/godbus/dbus/v5` | Indirecta de systray, solo Linux (no entra en Windows ni Mac) | BSD-2-Clause |

### Licencia

MIT: ver [LICENSE](LICENSE).

### Compilar desde el código

Requiere Go (versión en `go.mod`).

```bash
go test ./... && go vet ./...
# Windows (desde cualquier sistema; recursos de versión con go-winres)
go install github.com/tc-hib/go-winres@v0.3.3
go-winres make --in empaque/windows/winres.json --arch amd64 --out rsrc --file-version 1.0.0.0 --product-version v1.0.0
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -X main.version=v1.0.0" -o lector-nfc-teclado-windows.exe .
# Mac (en una Mac con Xcode Command Line Tools)
CGO_ENABLED=1 go build -trimpath -ldflags "-X main.version=v1.0.0" -o lector-nfc-teclado .
```

Los releases oficiales los compila **solo** GitHub Actions (`.github/workflows/release.yml`) desde una etiqueta `vX.Y.Z` de este repositorio.

---

## English

**Lector NFC a teclado** ("NFC reader to keyboard") is a small **Windows** and **Mac** tray app that reads the serial number (UID) of NFC cards, key fobs and tags placed on a **USB NFC reader** and **types it wherever the cursor is, followed by Enter**, like a keyboard-wedge reader. It lets you use PC/SC smart-card NFC readers with any program or web page that expects a keyboard-style reader. The app's interface is in Spanish.

- Lives as an icon next to the clock (Windows) or in the menu bar (Mac).
- **No network:** no internet access, no listening ports, no telemetry, no auto-update.
- Open source, [MIT](LICENSE) license. Code signing policy: [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md).

### Why

Most 13.56 MHz USB NFC readers (e.g. **ACS ACR1252U**) are **PC/SC smart-card readers**: they do not emulate a keyboard, so browsers and regular programs cannot read them. This app watches all PC/SC readers, requests each card's UID (APDU `FF CA 00 00 00`, PC/SC part 3 "Get Data") and types it.

### Compatible readers and cards

| Works | Not applicable |
|---|---|
| **13.56 MHz** USB NFC readers with a PC/SC (CCID) driver: **ACS** ACR1252U, ACR122U, ACR1255U-J1 (USB); **Identiv** uTrust 3700 F, CLOUD 3700 F; **HID Omnikey** 5022, 5422 and similar. | **125 kHz** proximity readers: they already type like a keyboard. |
| ISO 14443 A/B cards: **MIFARE** Classic, Ultralight, DESFire, **NTAG**; on many readers also FeliCa and ISO 15693. | Bluetooth-only readers that work through a phone app. |

The **SAM** slot of readers such as the ACR1252U is ignored.

### Install on Windows (10/11)

1. Download `lector-nfc-teclado-windows.exe` from **Releases**.
2. Save it in a permanent folder and double-click it. No installer, no admin rights.
3. If SmartScreen shows **"Windows protected your PC"**, click **More info → Run anyway**.
4. Find the waves icon next to the clock; its menu shows **Lector listo:** (reader ready) and your reader's name.

If your organization's antivirus blocks it, ask your security team for an exception by the file's **SHA-256 hash** (published as `SHA256SUMS.txt` in each release) or, for signed releases, by the publisher certificate.

### Install on Mac (macOS 11+, Intel and Apple Silicon)

1. Download `lector-nfc-teclado-mac.dmg` (or the `.zip`) from **Releases**.
2. Drag **Lector NFC a teclado** to **Applications**.
3. First launch: **right-click → Open** (macOS 15+: **System Settings → Privacy & Security → Open Anyway**).
4. Grant **Accessibility** permission (required to type).

### Usage

Click the target field, then tap a card: its UID (e.g. `04A23B1C5D8000`) is typed followed by Enter. Each card is typed **once** per tap. Menu: reader status, number format (hex — default —, decimal, reversed bytes), suffix (Enter, Tab, none), Pause, **Start with the system** (**off** by default; enable it from the menu), open log folder, About, Quit. Optional `config.json` (see the Spanish section).

### Privacy

- **No network code** (enforced by the `TestSinRed` test). No ports, no data sent anywhere, no update checks.
- Only the card's serial number is read and typed locally; card contents are not read.
- The rotating log (max 512 KB + one previous file) stores time, reader and event; card numbers are reduced to their **last 4 characters** (test `TestElRegistroNoAnotaElUIDCompleto`).
- "Start with the system" is only enabled if you tick it (Windows `HKCU\...\Run` value `LectorNFCTeclado`; Mac LaunchAgent `io.github.lectornfcteclado`).

### Uninstall

Untick **Iniciar con el sistema**, choose **Salir** (Quit), delete the `.exe` or the app, and optionally the `LectorNFCTeclado` config and log folders.

### Build from source

See the commands in the Spanish section. Official releases are built **only** by GitHub Actions (`.github/workflows/release.yml`) from a `vX.Y.Z` tag of this repository.

### License

MIT — see [LICENSE](LICENSE).
