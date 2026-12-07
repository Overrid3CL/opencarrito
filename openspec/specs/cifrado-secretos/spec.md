# cifrado-secretos Specification

## Purpose

Define cómo Opencarrito cifra los secretos que guarda en su base de datos, como las credenciales de pasarelas de pago, para que una copia de la base no los revele.

## Requirements

### Requirement: Cifrado autenticado con datos asociados

El sistema MUST cifrar los secretos con AES-256-GCM usando un nonce aleatorio distinto en cada operación, y MUST ligar cada texto cifrado a un contexto, de modo que solo se pueda descifrar presentando el mismo contexto.

#### Scenario: Ida y vuelta

- **WHEN** se cifra el texto `secreto` con el contexto `org-1:flow:live` y luego se descifra con el mismo contexto
- **THEN** el resultado es `secreto`

#### Scenario: Contexto distinto

- **WHEN** se intenta descifrar con el contexto `org-2:flow:live` un texto cifrado con `org-1:flow:live`
- **THEN** el descifrado devuelve un error y ningún texto

#### Scenario: Texto cifrado alterado

- **WHEN** se cambia un byte cualquiera del texto cifrado y se intenta descifrar
- **THEN** el descifrado devuelve un error

#### Scenario: Dos cifrados del mismo texto difieren

- **WHEN** se cifra dos veces el mismo texto con el mismo contexto
- **THEN** los dos textos cifrados son distintos

### Requirement: Formato con versión

El texto cifrado MUST empezar con un byte de versión de valor 1, seguido del nonce y del resultado del cifrado. Descifrar un texto con otra versión MUST devolver un error.

#### Scenario: Versión desconocida

- **WHEN** se intenta descifrar un texto cuyo primer byte es 2
- **THEN** el descifrado devuelve un error que indica versión no soportada

### Requirement: Clave maestra de configuración

El sistema MUST leer la clave maestra de la variable `OPENCARRITO_SECRETS_KEY`, codificada en base64 y de exactamente 32 bytes. Una clave presente pero mal formada MUST impedir el arranque.

#### Scenario: Clave válida

- **WHEN** el servidor arranca con una clave de 32 bytes en base64
- **THEN** la validación de configuración pasa

#### Scenario: Clave de largo incorrecto

- **WHEN** el servidor arranca con una clave de 16 bytes en base64
- **THEN** la validación de configuración falla y el mensaje nombra `OPENCARRITO_SECRETS_KEY`

#### Scenario: Sin clave

- **WHEN** el servidor arranca sin `OPENCARRITO_SECRETS_KEY`
- **THEN** la validación de configuración pasa y cualquier intento de cifrar o descifrar devuelve un error que indica que falta la clave
