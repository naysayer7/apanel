// Run from the repository root after Vite, with the same target as go build.
import { execFileSync } from 'node:child_process'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { dirname, join, relative } from 'node:path'

const read = path => readFileSync(path, 'utf8').trim()
const go = (...args) => execFileSync('go', args, { encoding: 'utf8' }).trim()
const notices = new Map()

// Keep a single copy of identical texts, with all applicable components listed.
function add(component, text) {
  if (!text?.trim()) throw new Error('Missing license text: ' + component)
  const body = text.trim()
  if (!notices.has(body)) notices.set(body, new Set())
  notices.get(body).add(component)
}

function collect(dir, component, required = true) {
  let licensed = false
  for (const file of readdirSync(dir).sort()) {
    if (!/^(licen[cs]e|copying|notice|copyright)(\.(txt|md|rst))?$/i.test(file)) continue
    add(component + ' — ' + file, read(join(dir, file)))
    if (/^(licen[cs]e|copying)/i.test(file)) licensed = true
  }
  if (required && !licensed) throw new Error('No license found for ' + component)
}

const [root, version] = go('env', 'GOROOT', 'GOVERSION').split('\n')
const goLicense = join(root, 'LICENSE')
add('Go runtime and standard library ' + version,
  read(existsSync(goLicense) ? goLicense : '/usr/share/licenses/golang/LICENSE'))

// Inspect only packages compiled for this target, including nested licenses.
const format = '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}@{{.Module.Version}}\t{{.Module.Dir}}\t{{.Dir}}{{end}}{{end}}'
const seen = new Set()
for (const line of go('list', '-deps', '-f', format, '.').split('\n').filter(Boolean)) {
  const [name, base, pkg] = line.split('\t')
  for (let dir = pkg; !seen.has(dir); dir = dirname(dir)) {
    seen.add(dir)
    const sub = relative(base, dir)
    collect(dir, sub ? name + '/' + sub : name, !sub)
    if (!sub) break
  }
}

// Vite reports bundled modules, but CSS imports (notably fonts) may be absent.
const bundled = JSON.parse(read('front/dist/.vite/licenses.json'))
if (!bundled.length) throw new Error('Empty Vite license report')
const direct = new Set()
for (const name of Object.keys(JSON.parse(read('front/package.json')).dependencies)) {
  const dir = join('front/node_modules', name)
  const { version } = JSON.parse(read(join(dir, 'package.json')))
  collect(dir, name + '@' + version)
  direct.add(name + '@' + version)
}
for (const { name, version, text } of bundled) {
  const component = name + '@' + version
  if (!direct.has(component)) add(component, text)
}

console.log('Third-party software included in apanel')
for (const [body, components] of notices) {
  console.log('\n' + '='.repeat(72) + '\n' + [...components].sort().join('\n') + '\n\n' + body)
}
