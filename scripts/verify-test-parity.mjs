#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'

const reference = process.argv[2] ?? process.env.INCUR_TS_REFERENCE
if (!reference) {
  console.error('Usage: INCUR_TS_REFERENCE=/path/to/wevm-incur node scripts/verify-test-parity.mjs')
  process.exit(2)
}

const referenceSrc = path.join(reference, 'src')
const ledgerPath = path.join(process.cwd(), 'TEST_PARITY_CASES.md')
const files = []

function walk(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const file = path.join(dir, entry.name)
    if (entry.isDirectory()) {
      walk(file)
      continue
    }
    if (/test(-d)?\.ts$/.test(entry.name)) files.push(file)
  }
}

walk(referenceSrc)

// The ledger records the starting line of each standalone declaration.
// A method call inside an assertion, such as /ok/.test(output), adds no case.
const testLine = /^\s*(?:test|it)(?:\.[A-Za-z]+)*\s*\(/
const current = []
for (const file of files.sort()) {
  const relative = path.relative(reference, file)
  const lines = fs.readFileSync(file, 'utf8').split(/\n/)
  for (let index = 0; index < lines.length; index++) {
    if (testLine.test(lines[index])) current.push(`${relative}:${index + 1}`)
  }
}

const ledger = fs.readFileSync(ledgerPath, 'utf8')
const mapped = [...ledger.matchAll(/`(src\/[^`:]+):(\d+)`/g)].map((match) => `${match[1]}:${match[2]}`)

if (current.length === 0) {
  console.error('No TypeScript test invocations found under ' + referenceSrc)
  process.exit(1)
}

const currentSet = new Set(current)
const mappedSet = new Set()
for (const entry of mapped) {
  if (mappedSet.has(entry)) {
    console.error('Duplicate parity ledger entry: ' + entry)
    process.exit(1)
  }
  mappedSet.add(entry)
}
const missing = current.filter((entry) => !mappedSet.has(entry))
const stale = mapped.filter((entry) => !currentSet.has(entry))

if (missing.length > 0 || stale.length > 0) {
  console.error('TypeScript test parity ledger is stale.')
  console.error(`current=${current.length} mapped=${mapped.length} missing=${missing.length} stale=${stale.length}`)
  if (missing.length > 0) console.error(`missing:\n${missing.slice(0, 25).join('\n')}`)
  if (stale.length > 0) console.error(`stale:\n${stale.slice(0, 25).join('\n')}`)
  process.exit(1)
}

console.log(`TypeScript test parity ledger matches ${current.length} current upstream test invocations.`)
