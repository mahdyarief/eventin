import { useMutation } from '@tanstack/react-query'
import { AlertTriangle } from 'lucide-react'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FieldError } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { useTextForm } from '@/hooks/use-text-form'
import {
  DEFAULT_EXPIRY_CHOICE,
  EXPIRY_OPTIONS,
  NEVER_EXPIRES_WARNING,
  expiryPayload,
  formatExpiryDate,
  type ExpiryChoice,
} from '@/lib/api-key-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { APIKeyCreated } from '@/lib/api/models/api-key'
import { apiKeyQueries } from '@/lib/api/queries/api-key'

import { DEFAULT_KEY_SCOPES, KEY_SCOPE_OPTIONS } from './key-scopes'

const MAX_NAME_LENGTH = 100

function expiryPreviewText(choice: ExpiryChoice, date: string): string | null {
  if (choice === 'never') return null
  const result = expiryPayload(choice, date)
  if (!result.ok || !result.payload.expires_at) return null
  return `Berlaku sampai ${formatExpiryDate(result.payload.expires_at)}`
}

export function APIKeyFormDialog({
  open,
  onOpenChange,
  onCreated,
  onCloseAutoFocus,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onCreated: (created: APIKeyCreated) => void
  onCloseAutoFocus?: (event: Event) => void
}) {
  const [scopes, setScopes] = useState<string[]>(DEFAULT_KEY_SCOPES)
  const [expiryChoice, setExpiryChoice] = useState<ExpiryChoice>(DEFAULT_EXPIRY_CHOICE)
  const [scopeError, setScopeError] = useState<string | null>(null)
  const [dateError, setDateError] = useState<string | null>(null)
  const [submitError, setSubmitError] = useState<string | null>(null)

  const createMutation = useMutation(apiKeyQueries.create)
  const pending = createMutation.isPending

  function resetExtras() {
    setScopes(DEFAULT_KEY_SCOPES)
    setExpiryChoice(DEFAULT_EXPIRY_CHOICE)
    setScopeError(null)
    setDateError(null)
    setSubmitError(null)
    createMutation.reset()
  }

  const form = useTextForm({ name: '', date: '' }, (values) => {
    if (pending) return
    setSubmitError(null)
    const name = values.name.trim()
    if (!name) {
      setSubmitError('Masukkan nama kunci API.')
      return
    }
    if (scopes.length === 0) {
      setScopeError('Pilih minimal satu hak akses.')
      return
    }
    const expiry = expiryPayload(expiryChoice, values.date)
    if (!expiry.ok) {
      setDateError(expiry.message)
      return
    }
    setScopeError(null)
    setDateError(null)
    createMutation.mutate(
      { name, scopes, ...expiry.payload },
      {
        onSuccess: (created) => {
          onCreated(created)
          form.reset({ name: '', date: '' })
          resetExtras()
        },
        onError: (error) => {
          setSubmitError(axiosErrorMessage(error))
        },
      },
    )
  })

  function handleOpenChange(nextOpen: boolean) {
    if (pending) return
    if (!nextOpen) {
      form.reset({ name: '', date: '' })
      resetExtras()
    }
    onOpenChange(nextOpen)
  }

  function toggleScope(value: string, checked: boolean) {
    setScopeError(null)
    setScopes((current) => {
      if (checked) return current.includes(value) ? current : [...current, value]
      return current.filter((item) => item !== value)
    })
  }

  function handleExpiryChange(value: string) {
    setExpiryChoice(value as ExpiryChoice)
    setDateError(null)
    setSubmitError(null)
  }

  const preview = expiryPreviewText(expiryChoice, form.values.date)

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent onCloseAutoFocus={onCloseAutoFocus}>
        <DialogHeader>
          <DialogTitle>Buat kunci API</DialogTitle>
          <DialogDescription>
            Kunci dipakai untuk menghubungkan agent AI atau integrasi eksternal ke server MCP.
          </DialogDescription>
        </DialogHeader>
        <form id="api-key-form" onSubmit={form.onSubmit} className="grid gap-5">
          <div className="grid gap-1.5">
            <Label htmlFor="api-key-name">Nama *</Label>
            <Input
              id="api-key-name"
              required
              maxLength={MAX_NAME_LENGTH}
              pattern=".*\S.*"
              title="Masukkan nama kunci API."
              placeholder="Agent Desain"
              disabled={pending}
              autoComplete="off"
              {...form.field('name')}
            />
          </div>

          <fieldset className="grid gap-2.5" disabled={pending}>
            <legend className="mb-1 text-sm font-medium">Hak *</legend>
            {KEY_SCOPE_OPTIONS.map((option) => {
              const id = `api-key-scope-${option.value}`
              const checked = scopes.includes(option.value)
              return (
                <div key={option.value} className="flex items-start gap-2.5 rounded-lg border p-3">
                  <Checkbox
                    id={id}
                    checked={checked}
                    aria-invalid={Boolean(scopeError)}
                    aria-describedby={scopeError ? 'api-key-scopes-error' : undefined}
                    onCheckedChange={(state) => toggleScope(option.value, state === true)}
                    className="mt-0.5"
                  />
                  <div className="grid gap-1">
                    <Label htmlFor={id} className="cursor-pointer leading-snug">
                      {option.label}
                      <span className="font-mono text-xs font-normal text-muted-foreground">
                        {option.value}
                      </span>
                    </Label>
                    <p className="text-xs leading-relaxed text-muted-foreground">
                      {option.description}
                    </p>
                  </div>
                </div>
              )
            })}
            <FieldError id="api-key-scopes-error">{scopeError}</FieldError>
          </fieldset>

          <fieldset className="grid gap-2.5" disabled={pending}>
            <legend className="mb-1 text-sm font-medium">Masa berlaku *</legend>
            <RadioGroup
              value={expiryChoice}
              onValueChange={handleExpiryChange}
              disabled={pending}
              className="grid gap-2"
            >
              {EXPIRY_OPTIONS.map((option) => {
                const id = `api-key-expiry-${option.value}`
                return (
                  <div key={option.value} className="grid gap-2">
                    <div className="flex items-center gap-2.5">
                      <RadioGroupItem id={id} value={option.value} />
                      <Label htmlFor={id} className="cursor-pointer font-normal">
                        {option.label}
                      </Label>
                    </div>
                    {option.value === 'date' && expiryChoice === 'date' && (
                      <div className="grid gap-1.5 pl-6">
                        <Label htmlFor="api-key-expires-on">Tanggal kedaluwarsa *</Label>
                        <Input
                          id="api-key-expires-on"
                          type="date"
                          variant="lg"
                          disabled={pending}
                          aria-invalid={Boolean(dateError)}
                          aria-describedby={dateError ? 'api-key-expires-on-error' : undefined}
                          value={form.values.date}
                          onChange={(event) => {
                            form.setValue('date', event.target.value)
                            setDateError(null)
                          }}
                        />
                        <FieldError id="api-key-expires-on-error">{dateError}</FieldError>
                      </div>
                    )}
                  </div>
                )
              })}
            </RadioGroup>

            {preview && <p className="text-xs text-muted-foreground">{preview}</p>}

            {expiryChoice === 'never' && (
              <div
                role="note"
                className="flex items-start gap-2.5 rounded-lg border border-warning/40 bg-warning-soft p-3 text-xs leading-relaxed text-warning"
              >
                <AlertTriangle className="mt-0.5 size-4 shrink-0" />
                <p>{NEVER_EXPIRES_WARNING}</p>
              </div>
            )}
          </fieldset>

          {submitError && (
            <p role="alert" className="text-sm text-destructive">
              Gagal membuat kunci API. {submitError}
            </p>
          )}
        </form>
        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            onClick={() => handleOpenChange(false)}
            disabled={pending}
          >
            Batal
          </Button>
          <Button type="submit" form="api-key-form" disabled={pending}>
            {pending ? 'Membuat…' : 'Buat kunci'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
