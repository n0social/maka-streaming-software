import { strict as assert } from 'node:assert'
import {
  MARKER,
  BUNDLE_FILE_LINES,
  patchCompressor,
  patchProjectNsi,
  assertBundleBlock,
} from './makalight-nsis-patch.mjs'

const sample = `!define NAME "MakaLight"
Section "install"
  File "MakaLight.exe"
SectionEnd
`

const { nsi, patched } = patchProjectNsi(sample)
assert.equal(patched, true)
assert.ok(nsi.includes(MARKER))
for (const line of BUNDLE_FILE_LINES) {
  assert.ok(nsi.includes(line), line)
}

const again = patchProjectNsi(nsi)
assert.equal(again.patched, false)
assert.equal(again.nsi, nsi)

const wailsStyle = `Section "Install"
  SetOutPath $INSTDIR
  !insertmacro wails.files
SectionEnd
`
const wailsPatch = patchProjectNsi(wailsStyle)
assert.equal(wailsPatch.patched, true)
assert.ok(wailsPatch.nsi.includes(MARKER))

try {
  patchProjectNsi('Section\n  SetOutPath $INSTDIR\n')
  assert.fail('expected patch failure without anchor')
} catch (e) {
  assert.match(String(e.message), /wails\.files/)
}

try {
  assertBundleBlock(`${MARKER}\n  File /r "..\\..\\bin\\relay"\n`)
  assert.fail('expected incomplete bundle failure')
} catch (e) {
  assert.match(String(e.message), /incomplete/)
}

delete process.env.MAKA_NSIS_FAST_COMPRESS
assert.equal(patchCompressor('Name "x"\n'), 'Name "x"\n')
process.env.MAKA_NSIS_FAST_COMPRESS = '1'
const zlibNsi = patchCompressor('Name "x"\n')
assert.match(zlibNsi, /SetCompressor \/FINAL zlib/)

console.log('makalight-nsis.test.mjs: ok')