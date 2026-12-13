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

## Excepciones

- **2026-12-13 — lista de comunas (`f1b-09-comunas`).** Las dos fuentes
  oficiales previstas (SUBDERE e INE) no se pudieron alcanzar desde el entorno
  de desarrollo. Por decisión del dueño del repositorio, la lista se toma del
  archivo `regiones-provincias-comunas.json` del repositorio público
  `github.com/hsvchcl/chilean-territorial-divisions` (licencia MIT, commit
  `8bd3d64d2934890266279180f6c2b23372b8b8f7`, del 2026-01-20). Condiciones:
  - Se toman solo datos: el código territorial y el nombre de cada comuna. La
    región sale de los dos primeros dígitos del código. No se copia código.
  - El archivo de datos cita el repositorio, el commit, la licencia y la fecha
    de consulta.
  - Ese repositorio no declara de dónde obtuvo sus datos, y la revisión le
    encontró errores. Se corrigieron y cada corrección queda anotada en el
    archivo de datos:
    - Cuatro nombres mal escritos o cortados: «Riconada» → «Rinconada»
      (05303), «Marichihue» → «Marchihue» (06204), «Ránqui» → «Ránquil» y
      «San Nico» → «San Nicolás» (Ñuble).
    - Catorce códigos de la Región de Ñuble. En todo el archivo los códigos
      de una provincia siguen el orden alfabético después de la capital; las
      tres provincias de Ñuble eran las únicas que no. Se reasignaron con esa
      regla (Bulnes 16102, Chillán Viejo 16103, El Carmen 16104, Pemuco
      16105, Pinto 16106, Quillón 16107, San Ignacio 16108; Coelemu 16203,
      Ninhue 16204, Portezuelo 16205, Ránquil 16206, Treguaco 16207;
      Coihueco 16302, Ñiquén 16303).
  - **Las correcciones no se pudieron comparar con una fuente del Estado.**
    Los nombres son evidentes; los códigos de Ñuble salen de la regla del
    propio archivo y de lo que recuerda quien revisó, no de un documento
    citable. Quedan pendientes de confirmar contra los Códigos Únicos
    Territoriales oficiales. Si la fuente oficial dice otra cosa, vale la
    fuente oficial y se corrige.
  - La excepción es solo para esta lista. El punto 5 sigue vigente para todo
    dato de referencia nuevo.

## Consecuencias

- Cualquiera puede usar, modificar y alojar Opencarrito sin depender de piezas
  que no puede obtener.
- Algunas piezas se reescriben aunque existan en otro lugar. Es el costo de un
  repositorio limpio.
- La regla va también en `AGENTS.md` y en la plantilla de pull request para que
  se revise en cada cambio.
