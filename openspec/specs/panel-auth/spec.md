# panel-auth Specification

## Purpose

Define cómo inician y cierran sesión los usuarios del panel de Opencarrito y qué driver de autenticación está activo en cada entorno.

## Requirements

### Requirement: Driver de autenticación configurable

El sistema MUST elegir el driver de autenticación del panel con la variable `AUTH_DRIVER`, que acepta `workos` y `dev`. Sin valor, el driver MUST ser `workos`. Un valor distinto MUST impedir el arranque con un mensaje que nombre la variable.

#### Scenario: Sin variable se usa WorkOS

- **WHEN** el servidor arranca sin `AUTH_DRIVER`
- **THEN** `GET /login` redirige al inicio de sesión de WorkOS, igual que antes de este change

#### Scenario: Valor desconocido

- **WHEN** el servidor arranca con `AUTH_DRIVER=otro`
- **THEN** la validación de configuración falla y el mensaje de error contiene `AUTH_DRIVER`

### Requirement: El driver dev está prohibido en producción

El sistema MUST rechazar la configuración cuando `APP_ENV` es `production` y `AUTH_DRIVER` es `dev`, y el proceso MUST terminar sin escuchar peticiones.

#### Scenario: Producción con driver dev

- **WHEN** el servidor arranca con `APP_ENV=production` y `AUTH_DRIVER=dev`
- **THEN** la validación de configuración devuelve un error que menciona `AUTH_DRIVER` y `production`

#### Scenario: Desarrollo con driver dev

- **WHEN** el servidor arranca con `APP_ENV=development` y `AUTH_DRIVER=dev`
- **THEN** la validación de configuración pasa aunque no haya ninguna variable `WORKOS_*`

### Requirement: Inicio de sesión local con correo

Con el driver `dev`, `GET /login` MUST mostrar un formulario con un único campo de correo y un aviso visible de que es un inicio de sesión de desarrollo. `POST /login` con un correo válido MUST abrir una sesión del panel para el usuario con ese correo y redirigir a `/`.

#### Scenario: Usuario nuevo

- **WHEN** se envía `POST /login` con un correo que no existe en `users`
- **THEN** se crea un usuario con ese correo, verificado y sin identificador de WorkOS
- **THEN** la respuesta redirige a `/` y la sesión queda abierta

#### Scenario: Usuario existente

- **WHEN** se envía `POST /login` con el correo de un usuario existente
- **THEN** no se crea otro usuario y la sesión queda abierta para el existente

#### Scenario: Correo inválido

- **WHEN** se envía `POST /login` con `no-es-correo`
- **THEN** la respuesta es un error de validación `422` sobre el campo `email` y no se abre sesión

#### Scenario: El correo se normaliza

- **WHEN** se envía `POST /login` con ` Ana@Example.COM `
- **THEN** la sesión se abre para el usuario `ana@example.com`

### Requirement: Registro y cierre de sesión con el driver dev

Con el driver `dev`, `GET /register` MUST redirigir a `/login`, y `POST /logout` MUST cerrar la sesión local y redirigir a `/login` sin contactar a WorkOS.

#### Scenario: Cerrar sesión

- **WHEN** un usuario con sesión envía `POST /logout`
- **THEN** la respuesta redirige a `/login`
- **THEN** una petición posterior a `/` redirige a `/login`

#### Scenario: Registro

- **WHEN** se pide `GET /register`
- **THEN** la respuesta redirige a `/login`

### Requirement: El driver workos no ofrece inicio de sesión local

Con el driver `workos`, `POST /login` MUST NOT abrir una sesión a partir de un correo enviado en el formulario.

#### Scenario: Formulario contra el driver workos

- **WHEN** el driver es `workos` y se envía `POST /login` con `email=ana@example.com`
- **THEN** no se abre ninguna sesión local
