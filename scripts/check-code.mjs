import { execFileSync } from 'node:child_process'
import { existsSync, lstatSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'

const staged = process.argv.includes('--staged')
const maxLines = 500
const maxBytes = 5000 * 4 // Tera estimates one token per four bytes.
const git = (...args) =>
  execFileSync('git', args, { stdio: ['ignore', 'pipe', 'inherit'], maxBuffer: 16777216 })
const paths = staged
  ? git('diff', '--cached', '--name-only', '--diff-filter=ACMRT', '-z')
  : git('ls-files', '--cached', '--others', '--exclude-standard', '-z')

let eslint
let prettier
const fromWeb = createRequire(new URL('../web/package.json', import.meta.url))

async function checkWeb(file, source) {
  const { ESLint } = fromWeb('eslint')
  eslint ??= new ESLint({ cwd: process.cwd() + '/web' })
  prettier ??= fromWeb('prettier')
  const filePath = process.cwd() + '/' + file
  const results = await eslint.lintText(source, { filePath })
  if (results.some((result) => result.errorCount)) {
    console.error((await eslint.loadFormatter('stylish')).format(results))
    process.exitCode = 1
  }
  const options = await prettier.resolveConfig(filePath)
  if (!(await prettier.check(source, { ...options, filepath: filePath }))) {
    console.error(file + ': run Prettier and stage the formatted file')
    process.exitCode = 1
  }
}

for (const file of new Set(paths.toString().split('\0'))) {
  if (
    !/(\.(go|[cm]?[jt]sx?|sql|sh|css|html|py)|(^|\/)(Makefile|Dockerfile)|^\.githooks\/[^/]+)$/.test(
      file,
    )
  )
    continue
  if (!staged && (!existsSync(file) || !lstatSync(file).isFile())) continue
  const data = staged ? git('show', ':' + file) : readFileSync(file)
  const source = data.toString()
  const lines = source.split('\n').length - Number(source === '' || source.endsWith('\n'))
  // The router plugin writes routeTree.gen.ts; it grows with the route count and cannot be split.
  const generated = file === 'web/src/routeTree.gen.ts'
  if (!generated && (lines > maxLines || data.length > maxBytes)) {
    console.error(
      `${file}: ${lines} lines, ${data.length} bytes. Split by responsibility (max ${maxLines} lines, ${maxBytes} bytes).`,
    )
    process.exitCode = 1
  }
  if (!staged) continue
  if (file.startsWith('web/') && /\.[jt]sx?$/.test(file) && file !== 'web/src/routeTree.gen.ts') {
    await checkWeb(file, source)
  }
}
