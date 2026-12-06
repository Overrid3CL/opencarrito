# ADR-0002: Autenticación del panel con WorkOS e inicio de sesión local para desarrollo

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

La base autentica a los usuarios del panel con WorkOS AuthKit: registro, inicio
de sesión, MFA y recuperación de contraseña ocurren en la interfaz alojada de
WorkOS. Sin credenciales de WorkOS, `/login` responde 503. Las pruebas de punta
a punta de la base todavía rellenan un formulario de correo y contraseña que ya
no existe.

Quien implementa los changes es un agente sin cuenta de WorkOS, y CI tampoco la
tiene.

## Decisión

1. **Producción usa WorkOS AuthKit.** Es decisión del autor del proyecto.
2. Se agrega un segundo driver, `AUTH_DRIVER=dev`, que muestra un formulario
   con solo el correo, crea el usuario si no existe y abre sesión.
3. El driver `dev` es **imposible de activar en producción**: con
   `APP_ENV=production` y `AUTH_DRIVER=dev` la configuración no valida y el
   proceso no arranca.
4. El valor por defecto es `AUTH_DRIVER=workos`.
5. **Los compradores nunca pasan por WorkOS.** El checkout es de invitado y se
   identifica con el token del pedido (ADR-0006).

## Consecuencias

- Agentes, CI y pruebas de punta a punta funcionan sin servicios externos.
- Autoalojar Opencarrito exige una cuenta de WorkOS. Es una dependencia externa
  del panel que la guía de instalación debe declarar con claridad.
- Si WorkOS no responde, los comerciantes no pueden entrar al panel, pero las
  ventas siguen: el checkout no depende de WorkOS.
- Hay que mantener dos caminos de inicio de sesión. El driver `dev` es mínimo a
  propósito para que ese costo sea bajo.

## Alternativas descartadas

- **Simular la API de WorkOS en las pruebas:** más código y más frágil que un
  driver de veinte líneas.
- **Autenticación propia con contraseña:** la base la eliminó; reintroducirla
  es trabajo de seguridad que no aporta a vender.
