import { Input } from '@/components/ui/input'
interface WhatsAppFieldProps {
  required: boolean
  inputProps: React.InputHTMLAttributes<HTMLInputElement>
}

/** The registrant's WhatsApp number; mandatory only when the event requires it. */
export function WhatsAppField({ required, inputProps }: WhatsAppFieldProps) {
  return (
    <label className="block text-sm font-bold">
      Nomor WhatsApp{' '}
      {required ? (
        <span className="text-destructive">*</span>
      ) : (
        <span className="font-normal text-muted-foreground">(opsional)</span>
      )}
      <Input
        variant="xl"
        className="mt-1.5 bg-card font-normal"
        type="tel"
        {...inputProps}
        autoComplete="tel"
        required={required}
        maxLength={30}
        pattern={required ? '[0-9+\\-\\s\\(\\)]{8,}' : undefined}
        title={required ? 'Masukkan nomor WhatsApp aktif, misalnya 081234567890.' : undefined}
      />
    </label>
  )
}
