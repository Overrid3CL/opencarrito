import { LegalDocument, type LegalEntity } from '@/components/legal/legal-document'
import type { PageProps } from '@/types'

type Props = PageProps<{ lastUpdated: string; entity: LegalEntity }>

/*
 * PLANTILLA. Texto genérico de ejemplo: reemplázalo por el contenido revisado
 * por tu abogado y actualiza `LastUpdated` en internal/feature/legal/legal.go.
 * Ver docs/paginas-legales.md.
 */
export default function Terms({ appName, lastUpdated, entity }: Props) {
  // Sin razón social configurada se usa la marca.
  const name = entity.legalName || appName

  return (
    <LegalDocument title="Términos y condiciones" lastUpdated={lastUpdated} entity={entity}>
      <section>
        <h2>1. El servicio</h2>
        <p>
          {appName} es un software que se entrega como servicio por internet (SaaS). Estos
          términos regulan el acceso y uso del servicio. Al crear una cuenta o usar {appName}{' '}
          aceptas estas condiciones; si no estás de acuerdo, no uses el servicio.
        </p>
      </section>

      <section>
        <h2>2. Cuentas y organizaciones</h2>
        <ul>
          <li>Cada persona usa credenciales propias y es responsable de mantenerlas en reserva.</li>
          <li>
            La cuenta se agrupa en organizaciones; el titular de la organización administra quién
            tiene acceso y con qué rol.
          </li>
          <li>La información entregada al registrarte debe ser verdadera y mantenerse actualizada.</li>
        </ul>
      </section>

      <section>
        <h2>3. Planes, cobros y término</h2>
        <p>
          El servicio puede ofrecerse con un período de prueba y planes de suscripción de pago.
          Los planes, precios y lo que incluye cada uno se muestran en la aplicación antes de
          contratar. [Describe aquí la periodicidad de cobro, renovación, cambios de precio,
          medios de pago, cancelación y qué ocurre con la cuenta al vencer la suscripción.]
        </p>
      </section>

      <section>
        <h2>4. Uso aceptable</h2>
        <ul>
          <li>No se permite usar el servicio para fines ilícitos ni para vulnerar su seguridad.</li>
          <li>No se permite revender ni sublicenciar el acceso sin autorización escrita.</li>
          <li>
            Una cuenta puede suspenderse ante un uso que ponga en riesgo el servicio o a otros
            clientes.
          </li>
        </ul>
      </section>

      <section>
        <h2>5. Datos de tu organización</h2>
        <p>
          Los datos que cada organización carga en {appName} son suyos. {name} los trata
          únicamente para prestar el servicio, conforme a la{' '}
          <a href="/privacy" className="underline underline-offset-4">
            política de privacidad
          </a>
          . [Indica aquí el plazo de conservación tras el término del contrato y cómo se
          exportan los datos.]
        </p>
      </section>

      <section>
        <h2>6. Disponibilidad y responsabilidad</h2>
        <p>
          Trabajamos para mantener el servicio disponible, pero no se garantiza que funcione sin
          interrupciones ni errores. [Define aquí los niveles de servicio, las limitaciones de
          responsabilidad y las exclusiones que apliquen a tu producto.]
        </p>
      </section>

      <section>
        <h2>7. Cambios a estos términos</h2>
        <p>
          Podemos actualizar estos términos; la fecha de última actualización figura al inicio
          del documento y los cambios relevantes se informarán con anticipación razonable.
        </p>
      </section>

      <section>
        <h2>8. Ley aplicable y contacto</h2>
        <p>
          [Indica la ley aplicable y los tribunales competentes.] Para consultas sobre estos
          términos, escribe a los datos de contacto indicados al pie de este documento.
        </p>
      </section>
    </LegalDocument>
  )
}
