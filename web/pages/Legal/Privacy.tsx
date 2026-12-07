import { LegalDocument, type LegalEntity } from '@/components/legal/legal-document'
import type { PageProps } from '@/types'

type Props = PageProps<{ lastUpdated: string; entity: LegalEntity }>

/*
 * PLANTILLA. Texto genérico de ejemplo: reemplázalo por el contenido revisado
 * por tu abogado y actualiza `LastUpdated` en internal/feature/legal/legal.go.
 * Ver docs/paginas-legales.md.
 */
export default function Privacy({ appName, lastUpdated, entity }: Props) {
  // Sin razón social configurada se usa la marca.
  const name = entity.legalName || appName

  return (
    <LegalDocument title="Política de privacidad" lastUpdated={lastUpdated} entity={entity}>
      <section>
        <h2>1. Quién es responsable</h2>
        <p>
          {name} es responsable del tratamiento de los datos personales que se describen en esta
          política, en relación con el servicio {appName}. Los datos de contacto figuran al pie
          de este documento.
        </p>
      </section>

      <section>
        <h2>2. Qué datos tratamos</h2>
        <ul>
          <li>
            <strong>Datos de la cuenta:</strong> nombre, correo electrónico y credenciales
            (la contraseña se almacena cifrada).
          </li>
          <li>
            <strong>Datos de uso y seguridad:</strong> registros de acceso, dirección IP,
            dispositivo y acciones relevantes, para proteger la cuenta y el servicio.
          </li>
          <li>
            <strong>Datos que cargas en tu organización:</strong> por ejemplo, tu cartera de
            clientes. Respecto de ellos, tu organización decide qué datos ingresa y con qué
            finalidad.
          </li>
          <li>
            <strong>Datos de facturación</strong>, si contratas un plan de pago.
          </li>
        </ul>
      </section>

      <section>
        <h2>3. Para qué los usamos</h2>
        <ul>
          <li>Prestar el servicio, autenticarte y mantener tu cuenta.</li>
          <li>Enviarte correos transaccionales (verificación, recuperación de acceso, avisos).</li>
          <li>Cobrar la suscripción y cumplir obligaciones legales y tributarias.</li>
          <li>Prevenir fraudes y abusos y mejorar la seguridad y estabilidad del servicio.</li>
        </ul>
        <p>No vendemos tus datos personales.</p>
      </section>

      <section>
        <h2>4. Con quién los compartimos</h2>
        <p>
          Usamos proveedores que tratan datos por nuestra cuenta (alojamiento, correo
          electrónico, pagos, monitoreo de errores). [Lista aquí los proveedores reales, el país
          donde se alojan los datos y las garantías de transferencia internacional.]
        </p>
      </section>

      <section>
        <h2>5. Cuánto tiempo los conservamos</h2>
        <p>
          Conservamos los datos mientras la cuenta esté activa y por el plazo adicional que
          exija la ley. [Indica los plazos de conservación y eliminación de tu producto.]
        </p>
      </section>

      <section>
        <h2>6. Tus derechos</h2>
        <p>
          Puedes solicitar acceso, rectificación, supresión, oposición y portabilidad de tus
          datos personales, y retirar tu consentimiento cuando corresponda. Escríbenos al
          contacto indicado al pie de este documento.
        </p>
      </section>

      <section>
        <h2>7. Cookies</h2>
        <p>
          Usamos cookies necesarias para mantener tu sesión, proteger los formularios y
          recordar preferencias como el tema claro u oscuro. [Detalla aquí si usas cookies de
          analítica u otras no esenciales.]
        </p>
      </section>

      <section>
        <h2>8. Cambios a esta política</h2>
        <p>
          Podemos actualizar esta política; la fecha de última actualización figura al inicio
          del documento. Los cambios relevantes se informarán con anticipación razonable. Los{' '}
          <a href="/terms" className="underline underline-offset-4">
            términos y condiciones
          </a>{' '}
          complementan esta política.
        </p>
      </section>
    </LegalDocument>
  )
}
