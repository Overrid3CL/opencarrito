import { reloadPage } from './reload'

type Props = {
  message: string
  reload: string
}

/** Aviso de versión distinta entre la entrada y el checkout. Cada archivo lo dibuja con su propio texto. */
export function VersionNotice({ message, reload }: Props) {
  return (
    <>
      <p class="oc-notice" role="alert">
        {message}
      </p>
      <div class="oc-lines" />
      <footer class="oc-footer">
        <button type="button" class="oc-continue" onClick={reloadPage}>
          {reload}
        </button>
      </footer>
    </>
  )
}
