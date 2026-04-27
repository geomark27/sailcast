# SailCast

CLI multi-cloud para colectar, cachear y exportar métricas de costo de AWS, Azure y GCP desde una sola herramienta, con arquitectura extensible basada en interfaces.

---

## Motivación

Las plataformas cloud exponen sus métricas de costo en APIs distintas, con formatos distintos y SDKs distintos. SailCast actúa como capa de normalización: cada provider traduce sus datos al mismo modelo de dominio (`Metric`), y el resto del sistema no sabe con quién está hablando.

El objetivo secundario es que agregar un nuevo provider (por ejemplo, Oracle Cloud) no requiera modificar nada del núcleo — solo implementar una interfaz y registrarse.

---

## Qué hace

```bash
sailcast collect                          # colecta de todos los providers habilitados
sailcast collect --providers aws,azure    # filtra providers
sailcast collect --days 7                 # rango de fechas
sailcast collect --exporter prometheus    # cambia formato de salida
sailcast providers                        # lista providers registrados
```

Flujo interno de un `collect`:

```
Config (YAML)
    └─► Registry          → instancia los providers habilitados
            └─► Ping      → valida credenciales y conectividad
            └─► FetchCosts → obtiene métricas del período
                    └─► [CachedProvider]   → cache-aside opcional (Redis)
                    └─► MetricStore        → persiste el resultado
                    └─► MetricsExporter    → stdout | JSON | Prometheus
```

---

## Principios de diseño

### SOLID

| Principio | Aplicación concreta |
|-----------|-------------------|
| **S** — Single Responsibility | Cada archivo tiene una única razón para cambiar. El registry solo registra, el cache solo habla con Redis, el exporter solo serializa. |
| **O** — Open/Closed | Agregar un provider = crear su package + un `import _` en el CLI. Nada del núcleo se toca. |
| **L** — Liskov Substitution | `CachedProvider` sustituye a cualquier `CostProvider` sin efectos secundarios. |
| **I** — Interface Segregation | 4 interfaces pequeñas y específicas en lugar de una mega-interfaz. |
| **D** — Dependency Inversion | El CLI depende de `core.CostProvider`, nunca de `aws.Provider` directamente. |

### Patrones de diseño

| Patrón | Dónde |
|--------|-------|
| **Strategy** | `CostProvider` (AWS / Azure / GCP intercambiables), `MetricsExporter` (stdout / JSON / Prometheus) |
| **Registry + Factory** | `providers/registry.go` — auto-registro via `init()` de cada provider |
| **Decorator** | `CachedProvider` envuelve cualquier provider añadiendo caché sin modificarlo |
| **Singleton** | Cliente de cada SDK cloud (`sync.Once`) — una instancia por proceso |
| **Repository** | `MetricStore` abstrae el motor de persistencia |
| **Chain of Responsibility** | Pipeline en `collect.go`: config → build → ping → fetch → store → export |
| **Value Object** | `CostFilter` — inmutable, describe una consulta sin identidad propia |

---

## Estructura del proyecto

```
sailcast/
│
├── main.go                         # Entry point — solo llama cmd.Execute()
├── go.mod
├── sailcast.yaml                   # Configuración por defecto
│
├── core/                           # Núcleo — sin dependencias externas
│   ├── metric.go                   # Modelo de dominio: Metric, CostFilter
│   ├── interfaces.go               # CostProvider, MetricStore, CacheLayer, MetricsExporter
│   └── errors.go                   # Errores tipados: ErrProviderNotFound, ErrInvalidConfig, ErrPingFailed
│
├── providers/                      # Registro y decoradores
│   ├── registry.go                 # Registry global thread-safe + Register() / Build() / Available()
│   ├── cached_provider.go          # Decorator: añade caché a cualquier CostProvider
│   ├── aws/
│   │   └── provider.go             # Singleton client + implementación CostProvider para AWS
│   ├── azure/
│   │   └── provider.go             # Implementación CostProvider para Azure
│   └── gcp/
│       └── provider.go             # Implementación CostProvider para GCP
│
├── store/                          # Implementaciones de MetricStore
│   └── memory/
│       └── store.go                # In-memory (tests y modo local sin infraestructura)
│   # (pendiente) dynamodb/
│   # (pendiente) cosmosdb/
│   # (pendiente) firestore/
│
├── cache/
│   └── redis/
│       └── cache.go                # Redis con connection pooling
│
├── exporter/
│   └── exporter.go                 # stdout, JSON, Prometheus + factory New(format)
│
├── config/
│   └── config.go                   # Load() desde YAML + validación + helpers
│
└── cmd/                            # CLI (cobra)
    ├── root.go                     # Comando raíz + flag --config
    ├── collect.go                  # sailcast collect — pipeline principal
    └── providers.go                # sailcast providers — lista providers registrados
```

---

## Configuración (`sailcast.yaml`)

```yaml
providers:
  aws:
    enabled: true
    options:
      region: "us-east-1"
  azure:
    enabled: false
    options:
      subscription_id: ""
      tenant_id: ""
  gcp:
    enabled: false
    options:
      project_id: ""
      credentials_file: ""

store:
  driver: "memory"           # memory | dynamodb | cosmosdb | firestore

cache:
  enabled: false
  addr: "localhost:6379"
  password: ""
  db: 0
  ttl: 5m

exporters:
  - "stdout"                 # stdout | json | prometheus
```

---

## Modelo de dominio

```
Metric
├── Provider    string            "aws" | "azure" | "gcp"
├── Service     string            "EC2" | "VM" | "Compute Engine" | ...
├── ResourceID  string
├── Cost        float64
├── Currency    string            "USD"
├── Timestamp   time.Time
└── Tags        map[string]string

CostFilter (Value Object)
├── StartDate   time.Time
├── EndDate     time.Time
├── Services    []string          filtro opcional por servicio
└── Tags        map[string]string filtro opcional por tags
```

---

## Estado actual

| Componente | Estado |
|------------|--------|
| Interfaces core | ✅ definidas |
| Errores tipados | ✅ |
| Registry + auto-registro | ✅ |
| Decorator CachedProvider | ✅ |
| Provider AWS | ✅ estructura — FetchCosts stub (pendiente Cost Explorer real) |
| Provider Azure | ✅ estructura — FetchCosts stub (pendiente Cost Management API) |
| Provider GCP | ✅ estructura — FetchCosts stub (pendiente Billing API) |
| Store memory | ✅ funcional |
| Store DynamoDB | ⬜ pendiente |
| Store CosmosDB | ⬜ pendiente |
| Store Firestore | ⬜ pendiente |
| Cache Redis | ✅ funcional |
| Exporters stdout / JSON / Prometheus | ✅ funcionales |
| CLI collect | ✅ funcional con stubs |
| CLI providers | ✅ |
| Tests | ⬜ pendiente |
| Docker Compose (app + Redis) | ⬜ pendiente |

---

## Próximos pasos

1. Implementar `FetchCosts` real en `providers/aws/provider.go` con AWS Cost Explorer API
2. Implementar `store/dynamodb/store.go` como primera DB real
3. Agregar tests unitarios (los stubs lo facilitan — solo mockear las interfaces del core)
4. Docker Compose para desarrollo local con Redis
5. Repetir para Azure y GCP una vez validado el patrón con AWS