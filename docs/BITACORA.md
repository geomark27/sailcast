# Bitácora de Desarrollo — SailCast

Registro cronológico de ajustes, decisiones de diseño y trabajo pendiente.

---

## [2026-04-27] — Sesión inicial

### Estructura del proyecto

- Creado el esqueleto inicial de carpetas y archivos `.go` con solo declaración de `package`.
- Reestructurado el esqueleto según la especificación detallada de `docs/SAILCAST.md`:
  - `core/` pasó de 4 archivos genéricos a 3 con nombres semánticos (`metric.go`, `interfaces.go`, `errors.go`)
  - `providers/aws/aws.go` → `providers/aws/provider.go`
  - `store/store.go` → `store/memory/store.go` (subdirectorio por driver)
  - `cache/cache.go` → `cache/redis/cache.go` (subdirectorio por implementación)
  - `cmd/` pasó de 3 subdirectorios (`collect/`, `report/`, `config/`) a 3 archivos planos (`root.go`, `collect.go`, `providers.go`)
  - `sailcloud.yaml` renombrado a `sailcast.yaml`

### Implementaciones completadas

| Componente | Archivo | Notas |
|---|---|---|
| Modelo de dominio | `core/metric.go` | `Metric` y `CostFilter` |
| Interfaces | `core/interfaces.go` | `CostProvider`, `MetricStore`, `CacheLayer`, `MetricsExporter` |
| Errores tipados | `core/errors.go` | `ErrProviderNotFound`, `ErrInvalidConfig`, `ErrPingFailed`, `ProviderError` |
| Registry | `providers/registry.go` | Thread-safe, auto-registro via `init()` |
| CachedProvider | `providers/cached_provider.go` | Decorator cache-aside |
| AWS client | `providers/aws/client.go` | Singleton con `sync.Once`, incluye cliente STS |
| AWS provider | `providers/aws/provider.go` | `Ping` + `FetchCosts` real via Cost Explorer API |
| Store memory | `store/memory/store.go` | In-memory con `sync.RWMutex` |
| Cache Redis | `cache/redis/cache.go` | `go-redis/v9`, serialización JSON, TTL configurable |
| Exporter | `exporter/exporter.go` | Formatos: `stdout`, `json`, `prometheus` |
| CLI root | `cmd/root.go` | Cobra, flag `--config` global |
| CLI collect | `cmd/collect.go` | Pipeline completo: config → build → ping → fetch → store → export |
| CLI providers | `cmd/providers.go` | Lista providers registrados |
| Config | `config/config.go` | Load desde YAML + validación + helpers |
| Config YAML | `sailcast.yaml` | Valores por defecto, AWS habilitado |

### Decisiones de diseño tomadas

- El AWS provider **usa `client.go` creado por el desarrollador** (singleton con `sts.Client` incluido). `provider.go` lo consume via `getClient()`.
- `cmd/collect.go` activa providers via **blank import** (`_ "github.com/geomark27/sailcast/providers/aws"`). Para agregar Azure o GCP, solo se agrega la línea correspondiente.
- El error de caché en `CachedProvider.FetchCosts` es **no fatal** — se loggea pero no interrumpe el flujo.
- `config.validate()` aplica defaults silenciosos: `store.driver = "memory"` y `cache.ttl = 5m`.

### Dependencias agregadas

| Módulo | Versión | Para qué |
|---|---|---|
| `github.com/redis/go-redis/v9` | v9.18.0 | Cache Redis |
| `github.com/aws/aws-sdk-go-v2/service/costexplorer` | v1.63.7 | AWS Cost Explorer API |
| `github.com/spf13/cobra` | v1.10.2 | CLI |
| `gopkg.in/yaml.v3` | v3.0.1 | Parseo de configuración |

---

---

## [2026-04-27] — Distribución cross-platform

### Implementaciones completadas

| Componente | Archivo | Notas |
|---|---|---|
| Version via ldflags | `internal/build/version.go` | `"dev"` en builds locales, tag real en releases |
| Auto-instalador | `internal/installer/installer.go` | Solo se activa en binarios de release (version != "dev") |
| Auto-updater | `internal/updater/updater.go` | Consulta GitHub API, descarga el binario del OS/arch actual |
| Comando version | `cmd/version.go` | `sailcast version` |
| Comando update | `cmd/update.go` | `sailcast update` — timeout 60s |
| Notificación de update | `cmd/root.go` | PersistentPostRun, goroutine con timeout 500ms, no bloquea |
| Makefile | `Makefile` | `build`, `build-all`, `run`, `lint`, `tidy`, `release*` |
| GitHub Actions | `.github/workflows/release.yml` | Se dispara con tag `v*`, publica binarios en Releases |

### Plataformas soportadas en build-all

| Binario | OS | Arquitectura |
|---|---|---|
| `sailcast-linux-amd64` | Linux | x86-64 |
| `sailcast-linux-arm64` | Linux | ARM64 (Raspberry Pi, AWS Graviton) |
| `sailcast-darwin-amd64` | macOS Intel | x86-64 |
| `sailcast-darwin-arm64` | macOS Apple Silicon | ARM64 |
| `sailcast-windows-amd64.exe` | Windows | x86-64 |

### Flujo de release

```
make release         → bump patch + git tag + git push
                           ↓
GitHub Actions       → go build para 5 plataformas
                           ↓
GitHub Releases      → binarios publicados automáticamente
```

### Decisiones de diseño

- El auto-instalador **nunca corre en builds locales** (`Version == "dev"`). Solo se activa al ejecutar un binario descargado de GitHub Releases.
- La verificación de updates es **no bloqueante**: goroutine con timeout de 500ms. Si GitHub tarda más, se omite silenciosamente.
- En Windows, el updater **renombra el exe actual a `.old`** antes de reemplazarlo (Windows no permite sobrescribir un exe en ejecución). El `.old` se limpia en la próxima actualización.
- Los nombres de los binarios en `dist/` deben coincidir exactamente con `binaryName()` en `internal/updater/updater.go`.

---

## Pendientes

### Providers

| Tarea | Prioridad | Notas |
|---|---|---|
| Implementar `providers/azure/provider.go` | Alta | `Ping` + `FetchCosts` via Cost Management API. El desarrollador lo implementará para aprender el patrón. |
| Implementar `providers/azure/client.go` | Alta | Singleton del SDK de Azure |
| Implementar `providers/gcp/provider.go` | Alta | `Ping` + `FetchCosts` via Cloud Billing API |
| Implementar `providers/gcp/client.go` | Alta | Singleton del SDK de GCP |
| Activar Azure y GCP en `cmd/collect.go` | Depende de lo anterior | Agregar `_ "github.com/geomark27/sailcast/providers/azure"` y GCP |

### Stores

| Tarea | Prioridad | Notas |
|---|---|---|
| `store/dynamodb/store.go` | Media | Primera DB real. Implementar `Save` y `Query` con DynamoDB SDK v2 |
| `store/cosmosdb/store.go` | Baja | Para usuarios en Azure |
| `store/firestore/store.go` | Baja | Para usuarios en GCP |
| Factory de stores en `config` | Media | Instanciar el store correcto según `store.driver` en el YAML |

### CLI

| Tarea | Prioridad | Notas |
|---|---|---|
| Activar `CachedProvider` en `collect.go` | Media | Hoy el cache existe pero no se usa en el pipeline |
| Integrar store factory en `collect.go` | Media | Hoy siempre usa `memory.New()`, ignorando `store.driver` del YAML |
| Soporte `--output` para escribir a archivo | Baja | Hoy el exporter solo escribe a stdout |

### Calidad

| Tarea | Prioridad | Notas |
|---|---|---|
| Tests unitarios de `core/` | Alta | Las interfaces facilitan mocks sin dependencias externas |
| Tests de `store/memory/store.go` | Alta | Caso base sin infraestructura |
| Tests de `providers/aws/provider.go` | Media | Mockear `costexplorer.Client` |
| Tests de `exporter/` | Media | Capturar stdout y validar formato |
| Docker Compose (app + Redis) | Baja | Para desarrollo local con caché activo |

### Infraestructura

| Tarea | Prioridad | Notas |
|---|---|---|
| `Dockerfile` | Baja | Build multi-stage con Go |
| `docker-compose.yml` | Baja | App + Redis para desarrollo local |
| GitHub Actions CI | Baja | `go build` + `go test` en PR |

---

## Patrón para implementar un nuevo provider

Para cuando se implemente Azure o GCP, el patrón es:

```
1. providers/<cloud>/client.go   → singleton del SDK (sync.Once)
2. providers/<cloud>/provider.go → implementa Name(), Ping(), FetchCosts()
                                   llama providers.Register() desde init()
3. cmd/collect.go                → agregar: _ "github.com/geomark27/sailcast/providers/<cloud>"
4. sailcast.yaml                 → habilitar el provider: enabled: true
```

No se toca nada del `core/` ni del resto del sistema.
