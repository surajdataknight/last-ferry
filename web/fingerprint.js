// Writes a fingerprint of the page's source next to the built page, so a Go
// test (internal/web/dist_test.go) fails when the build falls behind. Every
// file under web/ counts except node_modules, by path in byte order, with
// line endings as LF.
import { createHash } from 'node:crypto'
import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, relative, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('.', import.meta.url))

function walk(dir, out) {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name)
    if (e.isDirectory()) {
      if (e.name !== 'node_modules') walk(p, out)
    } else {
      out.push(relative(root, p).split(sep).join('/'))
    }
  }
  return out
}

const paths = walk(root, []).sort((a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b)))
const h = createHash('sha256')
for (const p of paths) {
  const text = readFileSync(join(root, p)).toString('latin1').replaceAll('\r\n', '\n')
  h.update(p + '\0')
  h.update(Buffer.from(text, 'latin1'))
  h.update('\0')
}
const sum = h.digest('hex')
writeFileSync(join(root, '..', 'internal', 'web', 'dist', 'source.sha256'), sum + '\n')
console.log('source fingerprint', sum)
