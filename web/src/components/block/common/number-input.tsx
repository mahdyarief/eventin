import React, { type ChangeEvent } from 'react'
import { NumericFormat, PatternFormat } from 'react-number-format'

import { inputVariants } from '@/components/ui/input'
import { cn } from '@/lib/utils'

export interface NumberInputProps {
  id?: string
  name?: string
  value?: string | number
  onBlur?: (e: ChangeEvent<HTMLInputElement>) => void
  onValueChange?: (value: string) => void
  placeholder?: string
  className?: string
  thousandSeparator?: boolean
  decimalScale?: number
  prefix?: string
  suffix?: string
  allowNegative?: boolean
  disabled?: boolean
  format?: string // For pattern format like phone numbers
  mask?: string
  type?: 'numeric' | 'pattern'
  min?: number
  minLength?: number
  max?: number
  maxLength?: number
}

const NumberInput = React.forwardRef<HTMLInputElement, NumberInputProps>(
  (
    {
      id,
      name,
      value,
      onBlur,
      onValueChange,
      placeholder,
      className,
      thousandSeparator = true,
      decimalScale = 2,
      prefix,
      suffix,
      allowNegative = true,
      disabled = false,
      format,
      mask,
      type = 'numeric',
      ...props
    },
    ref,
  ) => {
    const baseClassName = cn(inputVariants({ variant: 'lg' }), className)

    if (type === 'pattern' && format) {
      return (
        <PatternFormat
          data-slot="input"
          getInputRef={ref}
          id={id}
          name={name}
          format={format}
          mask={mask}
          value={value}
          onBlur={onBlur}
          onValueChange={(values) => onValueChange?.(values.value)}
          placeholder={placeholder}
          className={baseClassName}
          disabled={disabled}
          {...props}
        />
      )
    }

    return (
      <NumericFormat
        data-slot="input"
        getInputRef={ref}
        id={id}
        name={name}
        value={value}
        onBlur={onBlur}
        onValueChange={(values) => onValueChange?.(values.value)}
        thousandSeparator={thousandSeparator}
        decimalScale={decimalScale}
        fixedDecimalScale={decimalScale > 0}
        prefix={prefix}
        suffix={suffix}
        allowNegative={allowNegative}
        placeholder={placeholder}
        className={baseClassName}
        disabled={disabled}
        {...props}
      />
    )
  },
)

NumberInput.displayName = 'NumberInput'

export { NumberInput }
