import { useSelector } from '@tanstack/react-form'
import type { ChangeEvent, FormEvent } from 'react'

import { useAppForm } from './form'

// Native fields keep HTML validation. Convert dates and numbers only at submit.
export function useTextForm<Key extends string>(
  defaults: Record<Key, string>,
  submit: (values: Record<Key, string>) => void | Promise<void>,
) {
  const form = useAppForm({
    defaultValues: defaults as Record<string, string>,
    onSubmit: ({ value }) => submit(value),
  })
  const values = useSelector(form.store, (state) => state.values)
  const isDirty = useSelector(form.store, (state) => state.isDirty)
  function setValue(name: Key, value: string) {
    form.setFieldValue(String(name), value)
  }
  function field(name: Key) {
    return {
      name,
      value: values[name],
      onChange: (
        event: ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>,
      ) => {
        const value = event.target.value
        setValue(name, value)
      },
    }
  }
  function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void form.handleSubmit()
  }
  function reset(next?: Record<Key, string>) {
    form.reset(next ? { ...next } : undefined)
  }
  return { values: values as Record<Key, string>, field, onSubmit, reset, setValue, isDirty }
}
