# Guía de Usuario — SailCast

Esta guía está dirigida al usuario final. No necesitas conocer Go ni la arquitectura interna para seguirla.

---

## ¿Qué es SailCast?

SailCast es una herramienta de línea de comandos (CLI) que te permite **consultar cuánto estás gastando en la nube** — AWS, Azure y GCP — desde una sola terminal, con un solo comando.

En lugar de entrar a cada consola web por separado, SailCast conecta con las APIs de billing de cada proveedor, normaliza los datos y te los muestra en el formato que más te convenga: tabla en pantalla, JSON para procesar, o métricas para Prometheus.

---

## Instalación

### Opción A — Descargar el binario (recomendada)

No necesitas instalar Go ni ninguna dependencia.

1. Ve a [github.com/geomark27/sailcast/releases](https://github.com/geomark27/sailcast/releases)
2. Descarga el binario de tu sistema:

| Sistema | Archivo a descargar |
|---|---|
| Linux x86-64 | `sailcast-linux-amd64` |
| Linux ARM64 (Raspberry Pi, AWS Graviton) | `sailcast-linux-arm64` |
| macOS Intel | `sailcast-darwin-amd64` |
| macOS Apple Silicon (M1/M2/M3) | `sailcast-darwin-arm64` |
| Windows | `sailcast-windows-amd64.exe` |

3. Ejecútalo una vez — el instalador lo agrega automáticamente a tu PATH:

**Linux / macOS:**

```bash
chmod +x sailcast-linux-amd64
./sailcast-linux-amd64
```

Recarga tu shell al terminar:

```bash
source ~/.zshrc    # zsh (macOS por defecto)
source ~/.bashrc   # bash (Linux por defecto)
```

**Windows:**

Ejecuta `sailcast-windows-amd64.exe` desde PowerShell o con doble clic. Cierra y vuelve a abrir la terminal al terminar.

4. Verifica que quedó instalado:

```bash
sailcast version
```

---

### Opción B — Compilar desde el código fuente

Requiere [Go](https://go.dev/dl/) 1.21 o superior.

```bash
git clone https://github.com/geomark27/sailcast
cd sailcast
go build -o sailcast .
```

Muévelo al PATH manualmente:

```bash
# Linux / macOS
mv sailcast ~/.local/bin/

# Verifica que funciona
sailcast version
```

---

## Configuración inicial

SailCast se configura mediante un archivo YAML. Por defecto busca `sailcast.yaml` en la carpeta donde lo ejecutas.

### Crear tu archivo de configuración

Crea un archivo llamado `sailcast.yaml` con este contenido y edítalo según tus necesidades:

```yaml
providers:
  aws:
    enabled: true
    options:
      region: "us-east-1"       # La región principal de tu cuenta AWS
  azure:
    enabled: false              # Cambia a true cuando tengas las credenciales listas
    options:
      subscription_id: ""
      tenant_id: ""
  gcp:
    enabled: false              # Cambia a true cuando tengas las credenciales listas
    options:
      project_id: ""
      credentials_file: ""

store:
  driver: "memory"              # Por ahora solo memory está disponible

cache:
  enabled: false                # Activa esto si tienes Redis corriendo localmente
  addr: "localhost:6379"
  password: ""
  db: 0
  ttl: 5m

exporters:
  - "stdout"                    # Formato de salida por defecto
```

> Si solo usas AWS, puedes dejar Azure y GCP con `enabled: false`. SailCast solo consultará los providers habilitados.

---

## Configurar credenciales

### La forma recomendada — `sailcast init`

Ejecuta el asistente de configuración. Te pregunta las credenciales de cada provider y las guarda de forma segura en tu sistema:

```bash
sailcast init
```

Ejemplo de sesión:

```
Configuración de SailCast
──────────────────────────────────────────

── AWS ──────────────────────────────────────────────
¿Configurar AWS? [S/n]: s
  Access Key ID: AKIA...
  Secret Access Key: ****************
  Región [us-east-1]:
  ✓ AWS configurado

── Azure ─────────────────────────────────────────────
¿Configurar Azure? [s/N]: n

── GCP ───────────────────────────────────────────────
¿Configurar GCP? [s/N]: n

✓ Configuración guardada en: ~/.config/sailcast/config.yaml

Ahora puedes ejecutar:
  sailcast collect
```

Las credenciales se guardan en `~/.config/sailcast/config.yaml` con permisos `0600` — solo tu usuario puede leerlas. **Este archivo nunca debe commitearse al repositorio.**

El `sailcast.yaml` del proyecto queda limpio, sin secrets, y es seguro de versionar con git.

Si ejecutas `sailcast init` nuevamente te preguntará si deseas sobreescribir la configuración existente. Los datos actuales se conservan hasta que confirmes.

---

### Alternativas (sin usar `sailcast init`)

Si prefieres no guardar las credenciales en disco, SailCast las lee también desde:

**Variables de entorno** (para pruebas rápidas o CI/CD):

```bash
export AWS_ACCESS_KEY_ID="AKIA..."
export AWS_SECRET_ACCESS_KEY="..."
export AWS_REGION="us-east-1"
```

**AWS CLI** (si ya lo tienes configurado):

```bash
aws configure     # crea ~/.aws/credentials automáticamente
```

**IAM Role / Instance Profile** (en EC2, ECS, Lambda): no necesitas configurar nada — el SDK lo detecta automáticamente.

### Prioridad de credenciales

Cuando SailCast necesita autenticarse, busca en este orden:

```
1. ~/.config/sailcast/config.yaml   ← sailcast init
2. Variables de entorno             ← AWS_ACCESS_KEY_ID, etc.
3. ~/.aws/credentials               ← aws configure
4. IAM Role                         ← en instancias cloud
```

#### Permisos mínimos necesarios en AWS

El usuario o rol de IAM necesita al menos este permiso:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "ce:GetCostAndUsage",
      "Resource": "*"
    }
  ]
}
```

---

## Uso

### Ver los providers disponibles

Antes de colectar, puedes verificar qué providers tiene registrados SailCast:

```bash
sailcast providers
```

```
Providers registrados:
  • aws
```

---

### Colectar métricas de costo

El comando principal es `collect`. Consulta los providers habilitados en tu `sailcast.yaml` y muestra los costos.

```bash
sailcast collect
```

**Salida de ejemplo:**

```
→ aws: ping...
→ aws: fetch costs (30 días)...
→ aws: 42 métricas recolectadas

PROVIDER   SERVICE                              COST     CURRENCY
------------------------------------------------------------------
aws        Amazon EC2                        154.3200      USD
aws        Amazon RDS                         87.5000      USD
aws        Amazon S3                          12.0400      USD
aws        AWS Lambda                          0.0012      USD
aws        Amazon CloudFront                   3.2100      USD
```

---

### Opciones del comando `collect`

#### `--days` — Cambiar el período de consulta

Por defecto consulta los últimos 30 días. Puedes cambiarlo:

```bash
# Últimos 7 días
sailcast collect --days 7

# Últimos 90 días
sailcast collect --days 90
```

#### `--providers` — Filtrar providers

Si tienes varios providers habilitados pero solo quieres consultar uno:

```bash
# Solo AWS
sailcast collect --providers aws

# Solo Azure y GCP (cuando estén implementados)
sailcast collect --providers azure,gcp
```

#### `--exporter` — Cambiar el formato de salida

**Tabla en pantalla (default):**

```bash
sailcast collect --exporter stdout
```

```
PROVIDER   SERVICE                              COST     CURRENCY
------------------------------------------------------------------
aws        Amazon EC2                        154.3200      USD
aws        Amazon S3                          12.0400      USD
```

**JSON:**

```bash
sailcast collect --exporter json
```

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
  },
  {
    "Provider": "aws",
    "Service": "Amazon S3",
    "ResourceID": "",
    "Cost": 12.04,
    "Currency": "USD",
    "Timestamp": "2026-04-20T00:00:00Z",
    "Tags": {}
  }
]
```

**Prometheus:**

```bash
sailcast collect --exporter prometheus
```

```
# HELP sailcast_cost_usd Costo en USD por servicio y provider
# TYPE sailcast_cost_usd gauge
sailcast_cost_usd{provider="aws",service="Amazon EC2"} 154.3200
sailcast_cost_usd{provider="aws",service="Amazon S3"} 12.0400
sailcast_cost_usd{provider="aws",service="AWS Lambda"} 0.0012
```

#### `--config` — Usar un archivo de configuración diferente

```bash
sailcast collect --config /home/usuario/configs/produccion.yaml
```

Útil si manejas múltiples cuentas o entornos.

---

### Combinar opciones

Los flags se pueden combinar libremente:

```bash
# AWS, últimos 7 días, salida JSON
sailcast collect --providers aws --days 7 --exporter json

# Guardar los costos en un archivo
sailcast collect --exporter json > costos-abril.json

# Usar config de producción y exportar para Prometheus
sailcast collect --config prod.yaml --exporter prometheus
```

---

## Casos de uso comunes

### Revisar el gasto del mes en curso

```bash
sailcast collect --days 30
```

### Detectar qué servicio generó el mayor costo esta semana

```bash
sailcast collect --days 7 --exporter json | jq 'sort_by(.Cost) | reverse | .[0:5]'
```

> Requiere tener `jq` instalado.

### Exportar costos a un archivo para compartir

```bash
sailcast collect --exporter json > "costos-$(date +%Y-%m-%d).json"
```

### Automatizar la colecta diaria con cron

```bash
# Editar crontab
crontab -e

# Ejecutar cada día a las 8am y guardar el resultado
0 8 * * * /usr/local/bin/sailcast collect --exporter json >> /var/log/sailcast/costos.json
```

---

## Solución de problemas

### "ping falló" al ejecutar collect

Significa que SailCast no pudo conectarse a la API del provider. Causas comunes:

- Las credenciales no están configuradas o están vencidas
- El usuario/rol no tiene el permiso `ce:GetCostAndUsage`
- Hay un problema de red

Verifica tus credenciales:

```bash
# AWS: comprueba que el CLI puede conectarse
aws sts get-caller-identity
```

---

### "provider not found: aws"

El provider no está registrado en el binario. Asegúrate de estar usando la versión correcta del binario y de que `sailcast.yaml` tiene el provider con `enabled: true`.

---

### "no se pudo leer sailcast.yaml"

SailCast no encuentra el archivo de configuración. Verifica:

1. Que el archivo existe en el directorio actual:
   ```bash
   ls sailcast.yaml
   ```

2. O pasa la ruta explícitamente:
   ```bash
   sailcast collect --config /ruta/completa/sailcast.yaml
   ```

---

### "debe haber al menos un provider"

El archivo `sailcast.yaml` no tiene ningún provider definido o la sección `providers:` está vacía. Revisa que el YAML tenga al menos un entry bajo `providers:`.

---

### La salida JSON no se ve bien formateada

El JSON que produce SailCast ya tiene indentación. Si ves el JSON en una sola línea puede ser por el paginador del terminal. Prueba:

```bash
sailcast collect --exporter json | less
```

---

## Actualizar SailCast

SailCast verifica automáticamente si hay una nueva versión disponible al terminar cada comando y te avisa:

```
Nueva versión disponible: v1.2.0  →  sailcast update
```

Para actualizar, ejecuta:

```bash
sailcast update
```

El comando descarga el binario de la nueva versión para tu OS/arquitectura y reemplaza el ejecutable actual. No necesitas descargar nada manualmente.

> **Windows:** Reinicia la terminal después de actualizar.

Para ver la versión instalada:

```bash
sailcast version
# sailcast v1.1.0
```

---

## Referencia rápida

```
sailcast [comando] [flags]

Comandos:
  collect     Colecta métricas de costo de los providers habilitados
  providers   Lista los providers registrados
  update      Actualiza sailcast a la última versión
  version     Muestra la versión instalada

Flags globales:
  --config string   Archivo de configuración (default "sailcast.yaml")
  --help            Muestra ayuda

Flags de collect:
  --days int        Días de historial (default 30)
  --providers csv   Providers a usar: aws,azure,gcp
  --exporter string Formato de salida: stdout|json|prometheus
```
