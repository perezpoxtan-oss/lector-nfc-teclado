# Política de firma de código / Code signing policy

**Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).**

> Mientras la solicitud a SignPath Foundation no esté aprobada, los releases se publican **sin firma** (lo dice la nota de cada release). Cuando esté aprobada, todos los ejecutables de Windows de los releases se firman como se describe aquí.
>
> Until the SignPath Foundation application is approved, releases are published **unsigned** (each release note says so). Once approved, every Windows executable in a release is signed as described here.

## Qué se firma / What is signed

- `lector-nfc-teclado-windows.exe` de cada release de este repositorio (páginas **Releases**).
- Solo binarios compilados por **GitHub Actions** (runners alojados por GitHub) con el flujo público [`.github/workflows/release.yml`](.github/workflows/release.yml), a partir de una **etiqueta `vX.Y.Z`** de **este** repositorio público. Ningún binario compilado en una computadora personal se envía a firmar.
- No se firman binarios de terceros ni de otros proyectos.

Only `lector-nfc-teclado-windows.exe` from this repository's releases is signed, and only when built by GitHub Actions (GitHub-hosted runners) with the public `release.yml` workflow from a `vX.Y.Z` tag of this public repository. Nothing built on a personal machine is ever submitted for signing, and no third-party binaries are signed.

## Roles / Team roles

| Rol / Role | Quién / Who | Qué hace / Responsibilities |
|---|---|---|
| Autor / Author (committer) | [perezpoxtan-oss](https://github.com/perezpoxtan-oss) — José Francisco Canche Novelo | Escribe y sube cambios al repositorio. / Writes and pushes code. |
| Revisor / Reviewer | [perezpoxtan-oss](https://github.com/perezpoxtan-oss) — José Francisco Canche Novelo | Revisa toda contribución de personas que no son autoras (pull requests) antes de aceptarla. / Reviews every contribution from non-committers. |
| Aprobador / Approver | [perezpoxtan-oss](https://github.com/perezpoxtan-oss) — José Francisco Canche Novelo (dueño del proyecto / project owner) | Aprueba **manualmente** en SignPath cada solicitud de firma, después de comprobar que viene de una etiqueta de este repositorio y del flujo `release.yml`. / Manually approves every signing request in SignPath after checking it comes from a tag of this repository and the `release.yml` workflow. |

## Reglas / Rules

1. **MFA obligatoria** para todas las personas con rol en el proyecto, en GitHub y en SignPath. / **Multi-factor authentication is mandatory** for every team member on GitHub and SignPath.
2. Solo se firman compilaciones de **GitHub Actions** desde **etiquetas `vX.Y.Z`** de este repositorio público; el flujo comprueba el formato de la etiqueta y las pruebas (`go vet`, `go test`) deben pasar. / Only GitHub Actions builds from `vX.Y.Z` tags of this public repository are signed; tests must pass.
3. Cada solicitud de firma la aprueba una persona (aprobador) **a mano**; nunca se aprueba de forma automática. / Every signing request requires **manual** approval.
4. Las dependencias están fijadas en `go.mod`/`go.sum` (`go mod verify` en cada compilación) y las acciones de GitHub, por SHA. / Dependencies are pinned (`go.sum`, verified on every build) and GitHub Actions are pinned by commit SHA.
5. El nombre del producto («Lector NFC a teclado») y la versión (la de la etiqueta) quedan en los recursos de versión del `.exe` en cada compilación. / Product name and version are embedded in every build.
6. Si se sospecha un mal uso de la firma o una vulneración, se suspende la firma, se avisa a SignPath (support@signpath.io) y se colabora en la investigación. / Suspected misuse is reported to SignPath and investigated.

## Privacidad / Privacy policy

Este programa **no transfiere ninguna información** a otros sistemas de red, salvo que lo pida expresamente la persona que lo usa o quien lo instala. De hecho no contiene código de red: no usa internet, no abre puertos, no tiene telemetría ni actualizaciones automáticas. Solo lee el número de serie de las tarjetas NFC y lo teclea en la computadora local. El registro local guarda solo los últimos 4 caracteres de cada número.

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it. It contains no networking code at all: no internet access, no listening ports, no telemetry, no auto-update. It only reads NFC card serial numbers and types them on the local computer; the local log keeps only the last 4 characters of each number.
