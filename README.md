# SailCast

CLI multi-cloud para colectar, cachear y exportar métricas de costo de **AWS**, **Azure** y **GCP** desde una sola herramienta.

```
sailcast collect --days 7 --exporter json
```

---

## Qué hace

SailCast actúa como capa de normalización entre las distintas APIs de billing cloud. Cada provider traduce sus datos al mismo modelo de dominio (`Metric`), y el resto del sistema no sabe con quién está hablando.

```
sailcast.yaml
    └─► Registry          → instancia los providers habilitados
            └─► Ping      → valida credenciales y conectividad
            └─► FetchCosts → obtiene métricas del período
                    └─► [CachedProvider]   → cache-aside opcional (Redis)
                    └─► MetricStore        → persiste en memoria / DynamoDB / ...
                    └─► MetricsExporter    → stdout | json | prometheus
```

---

## Instalación

### Prerrequisitos

- Go 1.21 o superior
- Credenciales configuradas para los providers que vayas a usar (ver sección **Credenciales**)

### Compilar desde fuente

```bash
git clone https://github.com/geomark27/sailcast
cd sailcast
go build -o sailcast .
```

### Mover al PATH (opcional)

```bash
mv sailcast /usr/local/bin/
```

---

## Configuración

SailCast busca `sailcast.yaml` en el directorio actual. Puedes cambiar la ruta con `--config`.

```yaml
# sailcast.yaml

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

## Credenciales

SailCast no gestiona credenciales directamente — usa los mecanismos estándar de cada SDK.

### AWS

El SDK carga credenciales en este orden:

1. Variables de entorno:
   ```bash
   export AWS_ACCESS_KEY_ID="AKIA..."
   export AWS_SECRET_ACCESS_KEY="..."
   export AWS_REGION="us-east-1"
   ```

2. Archivo `~/.aws/credentials` (configurado con `aws configure`)

3. IAM Role / Instance Profile (si corre en EC2, ECS o Lambda)

El usuario o rol necesita al menos el permiso `ce:GetCostAndUsage` en IAM.

### Azure *(pendiente de implementación)*

```bash
export AZURE_SUBSCRIPTION_ID="..."
export AZURE_TENANT_ID="..."
export AZURE_CLIENT_ID="..."
export AZURE_CLIENT_SECRET="..."
```

### GCP *(pendiente de implementación)*

```bash
export GOOGLE_APPLICATION_CREDENTIALS="/ruta/a/credentials.json"
```

---

## Comandos

### `sailcast collect`

Colecta métricas de costo de los providers habilitados en `sailcast.yaml`.

```bash
sailcast collect [flags]
```

| Flag | Default | Descripción |
|---|---|---|
| `--days` | `30` | Días de historial a colectar |
| `--providers` | *(del YAML)* | Providers a usar, separados por coma: `aws,azure,gcp` |
| `--exporter` | *(del YAML)* | Formato de salida: `stdout`, `json`, `prometheus` |
| `--config` | `sailcast.yaml` | Ruta al archivo de configuración |

**Ejemplos:**

```bash
# Colecta los últimos 30 días de todos los providers habilitados
sailcast collect

# Solo AWS, últimos 7 días
sailcast collect --providers aws --days 7

# Salida en JSON
sailcast collect --exporter json

# Salida en JSON y redirigir a archivo
sailcast collect --exporter json > costos.json

# Usar un archivo de config diferente
sailcast collect --config /etc/sailcast/prod.yaml

# Salida en formato Prometheus (para scrapear con prometheus o pushgateway)
sailcast collect --exporter prometheus
```

**Salida `stdout` (default):**

```
→ aws: ping...
→ aws: fetch costs (30 días)...
→ aws: 42 métricas recolectadas

PROVIDER   SERVICE                        COST     CURRENCY
------------------------------------------------------------------
aws        Amazon EC2                  154.3200      USD
aws        Amazon S3                    12.0400      USD
aws        AWS Lambda                    0.0012      USD
```

**Salida `json`:**

```json
[
  {
    "Provider": "aws",
    "Service": "Amazon EC2",
    "ResourceID": "",
    "Cost": 154.32,
    "Currency": "USD",
    "Timestamp": "2026-04-20T00:00:00Z",
    "Tags": {}
  }
]
```

**Salida `prometheus`:**

```
# HELP sailcast_cost_usd Costo en USD por servicio y provider
# TYPE sailcast_cost_usd gauge
sailcast_cost_usd{provider="aws",service="Amazon EC2"} 154.3200
sailcast_cost_usd{provider="aws",service="Amazon S3"} 12.0400
```

---

### `sailcast providers`

Lista los providers registrados en el binario.

```bash
sailcast providers
```

```
Providers registrados:
  • aws
```

---

### Flags globales

| Flag | Default | Descripción |
|---|---|---|
| `--config` | `sailcast.yaml` | Ruta al archivo de configuración |
| `--help` | — | Muestra ayuda del comando |

---

## Estructura del proyecto

```
sailcast/
├── main.go                      # Entry point — llama cmd.Execute()
├── go.mod
├── sailcast.yaml                # Configuración por defecto
│
├── core/                        # Núcleo — sin dependencias externas
│   ├── metric.go                # Tipos: Metric, CostFilter
│   ├── interfaces.go            # Interfaces: CostProvider, MetricStore, CacheLayer, MetricsExporter
│   └── errors.go                # Errores tipados
│
├── providers/
│   ├── registry.go              # Registry global thread-safe
│   ├── cached_provider.go       # Decorator: añade caché a cualquier CostProvider
│   ├── aws/
│   │   ├── client.go            # Singleton del SDK de AWS
│   │   └── provider.go          # Implementación CostProvider para AWS
│   ├── azure/                   # Pendiente
│   └── gcp/                     # Pendiente
│
├── store/
│   └── memory/store.go          # Store in-memory (tests y modo local)
│
├── cache/
│   └── redis/cache.go           # Cache Redis con TTL
│
├── exporter/
│   └── exporter.go              # stdout | json | prometheus
│
├── config/
│   └── config.go                # Load() desde YAML + validación
│
├── cmd/
│   ├── root.go                  # Comando raíz + flag --config
│   ├── collect.go               # sailcast collect
│   └── providers.go             # sailcast providers
│
└── docs/
    ├── SAILCAST.md              # Especificación técnica y arquitectura
    └── BITACORA.md              # Registro de cambios y pendientes
```

---

## Agregar un nuevo provider

SailCast está diseñado para que agregar un nuevo cloud **no requiera tocar el núcleo**. Solo hay que:

1. Crear `providers/<cloud>/client.go` con el singleton del SDK
2. Crear `providers/<cloud>/provider.go` implementando `Name()`, `Ping()`, `FetchCosts()` y llamar `providers.Register()` desde `init()`
3. Agregar el blank import en `cmd/collect.go`:
   ```go
   _ "github.com/geomark27/sailcast/providers/<cloud>"
   ```
4. Habilitar el provider en `sailcast.yaml`

---

## Estado actual

| Componente | Estado |
|---|---|
| AWS — Ping + FetchCosts | Funcional |
| Azure | Pendiente |
| GCP | Pendiente |
| Store memory | Funcional |
| Store DynamoDB / CosmosDB / Firestore | Pendiente |
| Cache Redis | Implementado (desactivado por default) |
| Exporters stdout / json / prometheus | Funcionales |
| Tests | Pendiente |
| Docker Compose | Pendiente |

---

## Desarrollo local

```bash
# Compilar y ejecutar directamente
go run . collect --days 7

# Ver providers disponibles
go run . providers

# Compilar binario
go build -o sailcast .

# Verificar que compila todo el proyecto
go build ./...
```

---

## Licencia

MIT
