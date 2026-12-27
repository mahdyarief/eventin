import { readFileSync } from 'node:fs'

const title = readFileSync(process.argv[2], 'utf8').split(/\r?\n/, 1)[0]
const conventional =
  /^(feat|fix|docs|chore|style|refactor|ci|test|revert|perf)(\([^()\s]+\))?!?: \S/
const automatic = /^(Merge |Revert "|fixup! |squash! |amend! )/

if (
  !automatic.test(title) &&
  (!conventional.test(title) || title.length > 100 || title.endsWith('.'))
) {
  console.error(
    'Use a Conventional Commit header (max 100 characters), e.g. feat(tickets): add QR preview',
  )
  process.exitCode = 1
}
