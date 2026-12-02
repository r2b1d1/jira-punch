#!/usr/bin/env node
// Generates THIRD_PARTY_NOTICES.txt: the license text of every third-party Go
// module and npm package that ends up in a release binary.
//
// Usage (from the repository root, after `npm ci` in frontend/):
//   node scripts/gen-notices.mjs > THIRD_PARTY_NOTICES.txt
//
// Go modules are collected for linux and windows and merged, since the
// release ships both. npm packages are the production dependency tree only.
import { execFileSync } from 'node:child_process'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

const LICENSE_FILE = /^(licen[sc]e|copying|notice)(\..*)?$/i

function licenseTexts(dir) {
  const texts = []
  for (const name of readdirSync(dir).sort()) {
    if (LICENSE_FILE.test(name)) texts.push(readFileSync(join(dir, name), 'utf8').trim())
  }
  return texts
}

function run(cmd, args, opts = {}) {
  return execFileSync(cmd, args, { encoding: 'utf8', maxBuffer: 64 << 20, ...opts })
}

const entries = new Map() // "kind name@version" -> { name, version, license, texts }

// Go modules
const mainModule = run('go', ['list', '-m']).trim()
for (const goos of ['linux', 'windows']) {
  const out = run('go', ['list', '-deps', '-f', '{{with .Module}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}', './...'], {
    env: { ...process.env, GOOS: goos, CGO_ENABLED: '1' },
  })
  for (const line of out.split('\n')) {
    const [path, version, dir] = line.split('\t')
    if (!path || path === mainModule || !dir) continue
    const key = `go ${path}@${version}`
    if (entries.has(key)) continue
    entries.set(key, { name: path, version, license: 'Go module', texts: licenseTexts(dir) })
  }
}

// Bundled font (not an npm package)
entries.set('font Nunito', {
  name: 'Nunito (font)',
  version: '',
  license: 'OFL-1.1',
  texts: [readFileSync('frontend/src/assets/fonts/OFL.txt', 'utf8').trim()],
})

// npm production dependencies
const npmDirs = run('npm', ['ls', '--omit=dev', '--all', '--parseable'], { cwd: 'frontend' })
  .split('\n')
  .filter((d) => d && existsSync(join(d, 'package.json')) && d !== join(process.cwd(), 'frontend'))
for (const dir of npmDirs) {
  const pkg = JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8'))
  const key = `npm ${pkg.name}@${pkg.version}`
  if (entries.has(key)) continue
  const license = typeof pkg.license === 'string' ? pkg.license : pkg.license?.type || 'see license text'
  entries.set(key, { name: pkg.name, version: pkg.version, license, texts: licenseTexts(dir) })
}

const missing = [...entries.values()].filter((e) => e.texts.length === 0)
if (missing.length) {
  console.error(`No license file found for: ${missing.map((e) => `${e.name}@${e.version}`).join(', ')}`)
  process.exit(1)
}

const bar = '='.repeat(78)
const out = [
  'THIRD-PARTY NOTICES',
  '',
  'Jira Punch includes the third-party software listed below. Each component is',
  'distributed under its own license, reproduced in full after its name.',
  '',
]
for (const key of [...entries.keys()].sort()) {
  const e = entries.get(key)
  out.push(bar, `${e.name} ${e.version}  (${e.license})`, bar, '', [...new Set(e.texts)].join('\n\n---\n\n'), '')
}
process.stdout.write(out.join('\n'))
