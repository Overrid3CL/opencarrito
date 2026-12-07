import { router } from '@inertiajs/react'
import { useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Dropzone, DropzoneContent, DropzoneEmptyState } from '@/components/ui/dropzone'
import { FormItem } from '@/components/ui/form'
import { Label } from '@/components/ui/label'

type Props = {
  logoUrl?: string
}

export function OrgLogoUpload({ logoUrl }: Props) {
  const [uploading, setUploading] = useState(false)
  const formRef = useRef<HTMLFormElement>(null)

  const upload = (file: File) => {
    const fd = new FormData()
    fd.append('logo', file)
    setUploading(true)
    router.post('/settings/documents/logo', fd, {
      forceFormData: true,
      preserveScroll: true,
      onFinish: () => setUploading(false),
    })
  }

  const remove = () => {
    router.post('/settings/documents/logo/delete', {}, { preserveScroll: true })
  }

  return (
    <FormItem className="gap-3">
      <Label>Logo</Label>
      {logoUrl ? (
        <div className="flex items-center gap-4">
          <img
            src={logoUrl}
            alt="Logo de la organización"
            className="h-16 max-w-[160px] rounded border object-contain bg-white p-1"
          />
          <Button type="button" variant="outline" onClick={remove} disabled={uploading}>
            Quitar logo
          </Button>
        </div>
      ) : null}
      <form ref={formRef} encType="multipart/form-data" className="max-w-sm">
        <Dropzone
          accept={{ 'image/png': ['.png'], 'image/jpeg': ['.jpg', '.jpeg'] }}
          maxFiles={1}
          maxSize={2 * 1024 * 1024}
          disabled={uploading}
          onDrop={(files) => {
            const file = files[0]
            if (file) upload(file)
          }}
        >
          <DropzoneEmptyState />
          <DropzoneContent />
        </Dropzone>
      </form>
      <p className="text-xs text-muted-foreground">PNG o JPEG, máximo 2 MB. Se muestra en la aplicación y en los documentos que generes.</p>
    </FormItem>
  )
}
