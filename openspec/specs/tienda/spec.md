# tienda Specification

## Purpose

Define la configuración de comercio de una organización: sus datos públicos, sus métodos de entrega y los dominios desde los que su sitio puede usar el widget.

## Requirements

### Requirement: Una tienda por organización

El sistema MUST mantener como máximo una configuración de tienda por organización, y MUST crearla con valores por defecto la primera vez que un usuario con permiso abre Configuración → Tienda.

#### Scenario: Primera visita

- **WHEN** un usuario con el permiso `store.manage` abre `/settings/store` en una organización llamada `Poleras Ñuñoa` que aún no tiene tienda
- **THEN** la tienda queda creada con nombre público `Poleras Ñuñoa`, moneda `CLP`, despacho habilitado con costo 0 y retiro deshabilitado
- **THEN** existen una clave publicable de prueba y una real

#### Scenario: Segunda visita

- **WHEN** el mismo usuario abre `/settings/store` otra vez
- **THEN** no se crea otra tienda ni otras claves

### Requirement: Permiso para configurar

El sistema MUST exigir el permiso `store.manage` para ver o cambiar la configuración de la tienda. Los roles `owner` y `admin` lo tienen; `member` no.

#### Scenario: Miembro sin permiso

- **WHEN** un usuario con rol `member` pide `/settings/store`
- **THEN** la respuesta es 403

### Requirement: Datos y métodos de entrega

El sistema MUST guardar el nombre público (1 a 80 caracteres), un correo de avisos opcional, si hay despacho y su costo fijo, y si hay retiro en tienda y sus instrucciones (hasta 500 caracteres). Al menos un método de entrega MUST quedar habilitado.

#### Scenario: Guardar una configuración válida

- **WHEN** se guarda nombre `Poleras Ñuñoa`, correo `ventas@polerasnunoa.cl`, despacho habilitado con costo `3990` y retiro habilitado con instrucciones `Lunes a viernes de 10 a 18`
- **THEN** la configuración queda guardada y `GET /api/public/v1/config` devuelve esos valores

#### Scenario: Costo de envío con formato inválido

- **WHEN** se guarda el costo de envío `3.990` o `-1`
- **THEN** la respuesta marca el campo como inválido y no se guarda nada

#### Scenario: Ningún método de entrega

- **WHEN** se guarda con despacho y retiro deshabilitados
- **THEN** la respuesta indica que debe quedar al menos un método y no se guarda nada

#### Scenario: Correo inválido

- **WHEN** se guarda el correo de avisos `ventas@`
- **THEN** la respuesta marca el campo como inválido

### Requirement: Dominios permitidos

El sistema MUST guardar los dominios permitidos de la tienda como nombres de host en minúsculas, sin esquema, puerto, ruta ni prefijo `www.`, sin repetir, con un máximo de 20 por tienda.

#### Scenario: Normalización

- **WHEN** se agrega `https://WWW.PolerasNunoa.cl:443/tienda`
- **THEN** queda guardado `polerasnunoa.cl`

#### Scenario: Dominio repetido

- **WHEN** se agrega `www.polerasnunoa.cl` y ya existe `polerasnunoa.cl`
- **THEN** la respuesta indica que el dominio ya existe y no se duplica

#### Scenario: Entrada que no es un dominio

- **WHEN** se agrega `no es un dominio`, `http://` o el texto vacío
- **THEN** la respuesta marca el campo como inválido

#### Scenario: Eliminar

- **WHEN** se elimina un dominio de la tienda
- **THEN** deja de aparecer en la lista y las peticiones del widget desde ese dominio responden `origin_not_allowed`

### Requirement: Aislamiento entre organizaciones

El sistema MUST impedir que una organización lea o modifique la tienda, los dominios o las claves de otra.

#### Scenario: Eliminar un dominio ajeno

- **WHEN** un usuario de la organización A pide eliminar un dominio cuyo id pertenece a la organización B
- **THEN** la respuesta es 404 y el dominio de B sigue existiendo
