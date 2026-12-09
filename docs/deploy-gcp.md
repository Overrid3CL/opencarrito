# Guía de deploy en GCP — Opencarrito

Esta guía cubre el setup completo desde cero: Artifact Registry, Cloud SQL,
Secret Manager, Cloud Run (servicio + job de migraciones) y Cloud Build
conectado a GitHub para deploys automáticos en cada push a `main`.

---

## Prerequisitos

- Cuenta GCP con facturación activa
- [gcloud CLI](https://cloud.google.com/sdk/docs/install) instalado y autenticado
- Docker instalado localmente (solo para el primer push manual)
- Repositorio en GitHub

```bash
gcloud auth login
gcloud auth configure-docker us-central1-docker.pkg.dev
```

---

## Variables que usaremos

Definir en tu terminal antes de ejecutar los comandos:

```bash
export PROJECT_ID="tu-project-id"          # ID del proyecto GCP
export REGION="us-central1"
export SERVICE="opencarrito-api"
export REPO="opencarrito"
export DB_INSTANCE="opencarrito-db"
export IMAGE="$REGION-docker.pkg.dev/$PROJECT_ID/$REPO/api"
```

---

## 1. Configurar el proyecto

```bash
gcloud config set project $PROJECT_ID

gcloud services enable \
  run.googleapis.com \
  sqladmin.googleapis.com \
  artifactregistry.googleapis.com \
  cloudbuild.googleapis.com \
  secretmanager.googleapis.com
```

---

## 2. Artifact Registry

```bash
gcloud artifacts repositories create $REPO \
  --repository-format=docker \
  --location=$REGION \
  --description="Opencarrito API images"
```

---

## 3. Base de datos — Cloud SQL (PostgreSQL 16)

```bash
# Crear instancia (~2-3 minutos)
gcloud sql instances create $DB_INSTANCE \
  --database-version=POSTGRES_16 \
  --tier=db-f1-micro \
  --region=$REGION \
  --storage-type=SSD \
  --storage-size=10GB \
  --backup-start-time=03:00

# Crear base de datos
gcloud sql databases create opencarrito --instance=$DB_INSTANCE

# Crear usuario
gcloud sql users create opencarrito \
  --instance=$DB_INSTANCE \
  --password=CAMBIA_ESTO_POR_UNA_PASSWORD_SEGURA
```

Obtener la URL de conexión privada para Cloud Run:

```bash
# Anota el connectionName (formato: project:region:instance)
gcloud sql instances describe $DB_INSTANCE --format="value(connectionName)"
# Resultado ejemplo: mi-proyecto:us-central1:opencarrito-db
```

La `DATABASE_URL` para Cloud Run con el proxy integrado será:
```
postgresql://opencarrito:PASSWORD@localhost/opencarrito?host=/cloudsql/CONNECTION_NAME
```

> Si prefieres un Postgres gestionado externo, salta este paso y usa su
> `DATABASE_URL` directamente en los secrets de abajo.

---

## 4. Secret Manager

Guardar todas las variables sensibles en Secret Manager:

```bash
# DATABASE_URL
echo -n "postgresql://opencarrito:PASSWORD@localhost/opencarrito?host=/cloudsql/PROJECT:REGION:INSTANCE" \
  | gcloud secrets create DATABASE_URL --data-file=-

# Session y CSRF
echo -n "$(openssl rand -hex 32)" | gcloud secrets create SESSION_SECRET --data-file=-
echo -n "$(openssl rand -hex 32)" | gcloud secrets create CSRF_SECRET --data-file=-

# Clave maestra de credenciales de pasarela (32 bytes en base64)
echo -n "$(openssl rand -base64 32)" | gcloud secrets create OPENCARRITO_SECRETS_KEY --data-file=-

# Email (Resend)
echo -n "re_XXXXXXXXXXXX" | gcloud secrets create RESEND_API_KEY --data-file=-

# Storage R2 (obligatorio fuera de development)
echo -n "tu-account-id" | gcloud secrets create R2_ACCOUNT_ID --data-file=-
echo -n "tu-access-key" | gcloud secrets create R2_ACCESS_KEY_ID --data-file=-
echo -n "tu-secret-key" | gcloud secrets create R2_SECRET_ACCESS_KEY --data-file=-
```

Para actualizar un secret más adelante:

```bash
echo -n "nuevo-valor" | gcloud secrets versions add NOMBRE_SECRET --data-file=-
```

---

## 5. Cuenta de servicio para Cloud Run

```bash
gcloud iam service-accounts create opencarrito-run \
  --display-name="Opencarrito Cloud Run"

SA="opencarrito-run@$PROJECT_ID.iam.gserviceaccount.com"

# Acceso a Cloud SQL
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$SA" \
  --role="roles/cloudsql.client"

# Acceso a Secret Manager
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$SA" \
  --role="roles/secretmanager.secretAccessor"
```

---

## 6. Build y push inicial de la imagen

```bash
# Desde la raíz del repositorio
docker build -t $IMAGE:latest .
docker push $IMAGE:latest
```

O con Cloud Build directamente:

```bash
gcloud builds submit --tag $IMAGE:latest .
```

---

## 7. Cloud Run Job — Migraciones

```bash
gcloud run jobs create opencarrito-migrate \
  --image=$IMAGE:latest \
  --command=/migrate \
  --region=$REGION \
  --service-account=$SA \
  --task-timeout=5m \
  --set-secrets="DATABASE_URL=DATABASE_URL:latest" \
  --add-cloudsql-instances=$PROJECT_ID:$REGION:$DB_INSTANCE
```

Ejecutar migraciones manualmente (la primera vez):

```bash
gcloud run jobs execute opencarrito-migrate --region=$REGION --wait
```

Para otorgar el rol de plataforma (acceso a `/admin`) la imagen incluye `/platform-admin`; se puede ejecutar como job puntual con `--command=/platform-admin --args=grant,--email=ops@tu-dominio.cl,--yes` (mismos secrets que el job de migración). Ver [admin-plataforma.md](admin-plataforma.md).

---

## 8. Cloud Run Service — App principal

```bash
gcloud run deploy $SERVICE \
  --image=$IMAGE:latest \
  --region=$REGION \
  --port=8080 \
  --service-account=$SA \
  --min-instances=1 \
  --max-instances=5 \
  --memory=512Mi \
  --cpu=1 \
  --allow-unauthenticated \
  --add-cloudsql-instances=$PROJECT_ID:$REGION:$DB_INSTANCE \
  --set-secrets="\
DATABASE_URL=DATABASE_URL:latest,\
SESSION_SECRET=SESSION_SECRET:latest,\
CSRF_SECRET=CSRF_SECRET:latest,\
OPENCARRITO_SECRETS_KEY=OPENCARRITO_SECRETS_KEY:latest,\
RESEND_API_KEY=RESEND_API_KEY:latest,\
STORAGE_R2_ACCOUNT_ID=R2_ACCOUNT_ID:latest,\
STORAGE_R2_ACCESS_KEY_ID=R2_ACCESS_KEY_ID:latest,\
STORAGE_R2_SECRET_ACCESS_KEY=R2_SECRET_ACCESS_KEY:latest" \
  --set-env-vars="\
APP_ENV=production,\
PORT=8080,\
MAIL_DRIVER=resend,\
MAIL_FROM=Opencarrito <notificaciones@app.opencarrito.cl>,\
APP_BASE_URL=https://app.opencarrito.dev,\
MULTITENANT=true,\
STORAGE_DRIVER=r2,\
STORAGE_R2_BUCKET=tu-bucket"
```

> Las variables de entorno persisten entre deploys. Solo necesitas
> re-pasarlas si quieres cambiar algún valor.

---

## 9. Permisos de Cloud Build

```bash
# Número del proyecto (necesario para la cuenta de servicio de Cloud Build)
PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format="value(projectNumber)")
CB_SA="$PROJECT_NUMBER@cloudbuild.gserviceaccount.com"

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$CB_SA" \
  --role="roles/run.admin"

gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$CB_SA" \
  --role="roles/artifactregistry.writer"

gcloud iam service-accounts add-iam-policy-binding \
  $SA \
  --member="serviceAccount:$CB_SA" \
  --role="roles/iam.serviceAccountUser"

# Acceso a los secrets para que Cloud Build pueda inyectarlos en el job de migrate
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$CB_SA" \
  --role="roles/secretmanager.secretAccessor"
```

---

## 10. Cloud Build — Trigger automático desde GitHub

```bash
# Conectar el repositorio desde la consola web (requiere OAuth):
# Cloud Build → Repositorios → Conectar repositorio → GitHub → opencarrito

# Crear el trigger (una vez conectado el repo)
gcloud builds triggers create github \
  --name="deploy-main" \
  --repo-name="opencarrito" \
  --repo-owner="TU_GITHUB_USER" \
  --branch-pattern="^main$" \
  --build-config="cloudbuild.yaml" \
  --region=$REGION \
  --substitutions="\
_REGION=$REGION,\
_SERVICE=$SERVICE,\
_REPOSITORY=$REPO"
```

A partir de aquí cada `git push` a `main` dispara automáticamente:
build → push → migraciones → deploy.

---

## 11. Dominio custom

```bash
gcloud run domain-mappings create \
  --service=$SERVICE \
  --domain=app.opencarrito.dev \
  --region=$REGION
```

GCP devuelve los registros DNS a configurar en tu proveedor de dominio
(generalmente un CNAME apuntando a `ghs.googlehosted.com`).

Verificar estado:

```bash
gcloud run domain-mappings describe \
  --domain=app.opencarrito.dev \
  --region=$REGION
```

---

## Operaciones frecuentes

### Deploy manual sin push a GitHub

```bash
gcloud builds submit --config=cloudbuild.yaml \
  --substitutions="_REGION=$REGION,_SERVICE=$SERVICE,_REPOSITORY=$REPO" .
```

### Ver logs de la app en producción

```bash
gcloud run services logs read $SERVICE --region=$REGION --limit=100
```

### Ver logs de un deploy

```bash
# Listar builds recientes
gcloud builds list --region=$REGION --limit=5

# Ver logs de un build específico
gcloud builds log BUILD_ID --region=$REGION
```

### Actualizar una variable de entorno

```bash
gcloud run services update $SERVICE \
  --region=$REGION \
  --update-env-vars="CLAVE=NUEVO_VALOR"
```

### Actualizar un secret

```bash
echo -n "nuevo-valor" | gcloud secrets versions add NOMBRE_SECRET --data-file=-
# Luego redeploy para que Cloud Run tome la nueva versión
gcloud run services update $SERVICE --region=$REGION
```

### Rollback a una versión anterior

```bash
# Listar revisiones
gcloud run revisions list --service=$SERVICE --region=$REGION

# Enviar todo el tráfico a una revisión anterior
gcloud run services update-traffic $SERVICE \
  --region=$REGION \
  --to-revisions=NOMBRE_REVISION=100
```

---

## Costos estimados (uso moderado)

| Recurso | Costo aprox/mes |
|---|---|
| Cloud Run (1 instancia mínima, 512Mi) | ~$7 USD |
| Cloud SQL db-f1-micro | ~$9 USD |
| Artifact Registry (imágenes Docker) | ~$1 USD |
| Cloud Build (primeros 120 min/día gratis) | $0–2 USD |
| **Total** | **~$17–20 USD** |

> Para reducir costos, `--min-instances=0` hace que Cloud Run escale a
> cero cuando no hay tráfico (cold start de ~1-2s en el primer request).
