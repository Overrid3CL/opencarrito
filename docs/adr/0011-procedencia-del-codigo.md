# ADR-0011: Procedencia del código y de los datos

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Opencarrito es público y MIT. Su autor mantiene otros proyectos privados, y
quienes escriben el código son agentes que pueden tener acceso a ellos. El
producto se inspira en carritos propietarios que ya existen.

## Decisión

1. **La única base de código permitida es `boilerplate-saas-workos`** (MIT),
   importada una vez (ADR-0001). Se conserva su aviso de copyright en `NOTICE`.
2. **No entra nada de repositorios privados:** ni código, ni SQL, ni textos, ni
   datos, ni nombres de servicios internos. Si un agente tiene acceso a uno, no
   lo usa como fuente.
3. **No entra nada de productos propietarios:** ni código, ni CSS, ni
   plantillas, ni textos de interfaz o de correos, ni archivos de traducción.
   Usar nombres de atributos HTML parecidos por comodidad del desarrollador es
   una decisión de diseño; copiar implementación no.
4. **Lo que hace falta y no está en la base se escribe desde cero** a partir de
   especificaciones públicas: validación de RUT, cálculo de IVA, adaptadores de
   pasarela, regiones.
5. **Datos de referencia** (regiones, comunas): solo de fuentes oficiales
   públicas, citando la fuente y la fecha en el archivo.
6. **Integraciones con servicios de terceros** se hacen contra su documentación
   pública. No se integran servicios privados del autor: cuando una función
   necesite un proveedor (documentos tributarios, correo), se define una
   interfaz y se implementa contra proveedores disponibles para cualquiera.
7. **Dependencias:** solo licencias MIT, BSD, Apache-2.0, ISC o MPL-2.0.
   Antes de publicar una versión se revisan con una herramienta de licencias.

## Consecuencias

- Cualquiera puede usar, modificar y alojar Opencarrito sin depender de piezas
  que no puede obtener.
- Algunas piezas se reescriben aunque existan en otro lugar. Es el costo de un
  repositorio limpio.
- La regla va también en `AGENTS.md` y en la plantilla de pull request para que
  se revise en cada cambio.
