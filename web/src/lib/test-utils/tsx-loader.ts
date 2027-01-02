import { existsSync, readFileSync } from 'node:fs'
import { registerHooks } from 'node:module'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

const SRC = new URL('../../', import.meta.url)
const STUB_SCHEME = 'eventin-test:stub/'
const EXTENSIONS = ['.tsx', '.ts', '/index.ts']

function resolveSource(specifier: string, parentURL: string | undefined): string | null {
  const isAlias = specifier.startsWith('@/')
  if (!isAlias && !specifier.startsWith('.')) return null
  const base = isAlias ? new URL(specifier.slice(2), SRC) : new URL(specifier, parentURL)
  const extension = EXTENSIONS.find((candidate) => existsSync(fileURLToPath(base.href + candidate)))
  return extension ? base.href + extension : null
}

/**
 * Imports an app module (path relative to web/src) the way Vite resolves it, so tests can
 * render real components. `stubs` maps import specifiers to replacement module source.
 */
export async function importApp<T>(path: string, stubs: Record<string, string>): Promise<T> {
  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      if (specifier in stubs) return { url: STUB_SCHEME + specifier, shortCircuit: true }
      const source = context.parentURL?.includes('/node_modules/')
        ? null
        : resolveSource(specifier, context.parentURL)
      return source ? { url: source, shortCircuit: true } : nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url.startsWith(STUB_SCHEME)) {
        const source = stubs[url.slice(STUB_SCHEME.length)]
        return { format: 'module', shortCircuit: true, source }
      }
      if (!url.endsWith('.tsx')) return nextLoad(url, context)
      const source = ts.transpileModule(readFileSync(fileURLToPath(url), 'utf8'), {
        compilerOptions: {
          module: ts.ModuleKind.ESNext,
          target: ts.ScriptTarget.ES2022,
          jsx: ts.JsxEmit.ReactJSX,
        },
      }).outputText
      return { format: 'module', shortCircuit: true, source }
    },
  })
  try {
    return (await import(new URL(path, SRC).href)) as T
  } finally {
    hooks.deregister()
  }
}
