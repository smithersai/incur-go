import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const script = fileURLToPath(new URL('./verify-test-parity.mjs', import.meta.url))
const row = '| 1 | `src/Cli.test.ts:1` | cli | exits | cli_test.go |'

function run(t, ledger, code = "it('exits', () => {})") {
  const root = mkdtempSync(join(tmpdir(), 'incur-parity-'))
  t.after(() => rmSync(root, { recursive: true, force: true }))
  mkdirSync(join(root, 'src'))
  writeFileSync(join(root, 'src/Cli.test.ts'), code)
  writeFileSync(join(root, 'TEST_PARITY_CASES.md'), ledger)
  return spawnSync(process.execPath, [script, root], { cwd: root, encoding: 'utf8' })
}

test('maps a current TypeScript case once', (t) => {
  const result = run(t, row)
  assert.equal(result.status, 0, result.stderr)
  assert.match(result.stdout, /matches 1 current/)
})

test('rejects an empty source and ledger', (t) => {
  const result = run(t, '', '')
  assert.equal(result.status, 1)
  assert.match(result.stderr, /No TypeScript test invocations/)
})

test('rejects duplicate case coordinates even if no mapping is missing', (t) => {
  const result = run(t, [row, row].join('\n'))
  assert.equal(result.status, 1)
  assert.match(result.stderr, /Duplicate.*Cli\.test\.ts:1/)
})

test('a line move reports both the missing and stale coordinates', (t) => {
  const result = run(t, row, "\nit('exits', () => {})")
  assert.equal(result.status, 1)
  assert.match(result.stderr, /missing=1 stale=1/)
})

test('ignores a regular expression call and a commented-out case', (t) => {
  const result = run(t, row, [
    "it('exits', () => {",
    "  expect(/ok/.test(out)).toBe(true)",
    "  // test('skipped', () => {})",
    "})",
  ].join('\n'))
  assert.equal(result.status, 0, result.stderr)
  assert.match(result.stdout, /matches 1 current/)
})

test('tracks the line where a chained parameterized case starts', (t) => {
  const result = run(t, row, "  test.concurrent.each([1])('value', () => {})")
  assert.equal(result.status, 0, result.stderr)
  assert.match(result.stdout, /matches 1 current/)
})
