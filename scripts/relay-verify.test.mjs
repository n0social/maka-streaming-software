import assert from 'node:assert/strict'
import { formatVerifyReport, verifyCheckLabel } from '../src/shared/relay-verify.ts'
assert.equal(verifyCheckLabel('relay-port'), 'Port 38473')
assert.match(formatVerifyReport({ ok: false, summary: 'fix', checks: [{ name: 'relay-node', ok: false, detail: 'm', hint: 'fix' }] }), /What to try/)
console.log('relay-verify.test.mjs: ok')
