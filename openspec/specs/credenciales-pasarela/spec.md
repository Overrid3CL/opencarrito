# credenciales-pasarela Specification

## Purpose

Define cómo una tienda guarda las credenciales de sus pasarelas de pago, separadas por modo de prueba y modo real, sin que puedan leerse desde la base de datos, el panel, la API ni los logs.

## Requirements

### Requirement: Credenciales cifradas por tienda, pasarela y modo

El sistema MUST guardar las credenciales de cada pasarela por organización y por modo, cifradas con la clave maestra y ligadas al contexto `<org_id>:<pasarela>:<test|live>`.

#### Scenario: Guardar credenciales

- **WHEN** un usuario con `payment.manage` guarda las credenciales de prueba de `flow`
- **THEN** la columna `credentials_enc` de esa fila no contiene ninguno de los valores en claro
- **THEN** las credenciales del modo real de esa tienda no cambian

#### Scenario: Fila copiada a otra tienda

- **WHEN** el contenido cifrado de la tienda A se copia a la fila de la tienda B
- **THEN** leer las credenciales de B devuelve un error y ninguna credencial

### Requirement: Las credenciales nunca se devuelven

El sistema MUST NOT incluir credenciales en ninguna respuesta HTTP, propiedad de página, registro de auditoría, log ni evento de pago. El panel MUST mostrar solo si están configuradas y los últimos 4 caracteres del identificador público de la credencial.

#### Scenario: Página de pagos

- **WHEN** un usuario abre Configuración → Pagos con credenciales ya guardadas
- **THEN** las propiedades de la página no contienen el secreto y muestran `configurado` con la pista `••••` seguida de 4 caracteres

#### Scenario: Auditoría

- **WHEN** se guardan credenciales
- **THEN** existe un registro de auditoría `payment.credentials_updated` con la pasarela y el modo, sin ningún valor

### Requirement: Permiso para administrar pagos

El sistema MUST exigir el permiso `payment.manage` para ver o cambiar la configuración de pasarelas. `owner` y `admin` lo tienen; `member` no.

#### Scenario: Miembro sin permiso

- **WHEN** un usuario con rol `member` pide `/settings/payments`
- **THEN** la respuesta es 403

### Requirement: Habilitar exige credenciales completas

El sistema MUST permitir habilitar una pasarela en un modo solo si todas sus credenciales obligatorias están guardadas para ese modo.

#### Scenario: Habilitar sin credenciales

- **WHEN** se intenta habilitar `flow` en modo de prueba sin credenciales de prueba guardadas
- **THEN** la respuesta indica que faltan credenciales y la pasarela sigue deshabilitada

#### Scenario: Habilitar con credenciales

- **WHEN** hay credenciales de prueba guardadas y se habilita `flow` en modo de prueba
- **THEN** `GET /api/public/v1/config` con la clave de prueba incluye `{"id":"flow","label":"Flow"}`
- **THEN** la configuración con la clave real no incluye `flow`

#### Scenario: Deshabilitar con un pago en curso

- **WHEN** se deshabilita `flow` mientras hay un pago `pending` de esa pasarela
- **THEN** no se pueden iniciar pagos nuevos con `flow`
- **THEN** la reconciliación de ese pago sigue pudiendo consultar a Flow

### Requirement: Modo real solo para pasarelas verificadas

El sistema MUST rechazar la habilitación en modo real de una pasarela que se declara no verificada para cobros reales, tenga o no credenciales guardadas. El modo de prueba MUST NOT verse afectado.

#### Scenario: Pasarela no verificada en modo real

- **WHEN** se intenta habilitar en modo real una pasarela que se declara no verificada y que tiene credenciales reales guardadas
- **THEN** la respuesta indica que la pasarela todavía no está verificada para cobros reales
- **THEN** la pasarela sigue deshabilitada en modo real

#### Scenario: Pasarela no verificada en modo de prueba

- **WHEN** esa misma pasarela tiene credenciales de prueba guardadas y se habilita en modo de prueba
- **THEN** queda habilitada en modo de prueba

#### Scenario: Aviso en el panel

- **WHEN** un usuario abre Configuración → Pagos y hay una pasarela que se declara no verificada
- **THEN** las propiedades de la página traen `liveAvailable` falso para esa pasarela

### Requirement: Clave maestra obligatoria en producción

En producción el servidor MUST negarse a arrancar sin `OPENCARRITO_SECRETS_KEY`.

#### Scenario: Producción sin clave maestra

- **WHEN** el servidor arranca con `APP_ENV=production` y sin `OPENCARRITO_SECRETS_KEY`
- **THEN** el proceso termina con un error que nombra la variable

#### Scenario: Desarrollo sin clave maestra

- **WHEN** en desarrollo, sin clave maestra, se intentan guardar credenciales
- **THEN** la respuesta indica que falta configurar `OPENCARRITO_SECRETS_KEY` y no se guarda nada

### Requirement: Aislamiento entre organizaciones

Toda lectura y escritura de credenciales MUST filtrar por organización.

#### Scenario: Credenciales de otra tienda

- **WHEN** la tienda A y la tienda B guardan credenciales distintas de `flow`
- **THEN** un cobro de la tienda A se crea con las credenciales de A y nunca con las de B
