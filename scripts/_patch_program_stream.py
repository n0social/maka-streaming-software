#!/usr/bin/env python3
from pathlib import Path

html = Path('src/renderer/app.html').read_text()
old = """            <div class="program-label">
              Program
              <span class="program-mode">• Live Output</span>
            </div>"""
new = """            <div class="program-label" id="program-label">
              <span class="program-label-kicker">Program</span>
              <span class="program-label-dot" aria-hidden="true">•</span>
              <span class="program-mode">Live Output</span>
            </div>"""
if old in html:
    Path('src/renderer/app.html').write_text(html.replace(old, new, 1))

ts = Path('src/renderer/app.ts').read_text()
if 'readme-hero-parity' not in ts:
    ts = ts.replace(
        "} from '../shared/studio-controls'\n",
        "} from '../shared/studio-controls'\nimport {\n  README_HERO_STREAM_INFO,\n  readmeHeroStreamCategory,\n  readmeHeroStreamTitle,\n} from '../shared/readme-hero-parity'\n",
        1,
    )
if 'const streamThumb = ' not in ts:
    ts = ts.replace(
        "const streamThumbImg = document.getElementById('stream-thumb-img') as HTMLImageElement",
        "const streamThumb = document.getElementById('stream-thumb') as HTMLElement\nconst streamThumbImg = document.getElementById('stream-thumb-img') as HTMLImageElement",
    )
old_sync = """function syncStreamInfoFields(): void {
  const title = relayStudioSettings.streamTitle.trim()
  const game = relayStudioSettings.streamCategory.trim()
  streamTitleText.textContent = title
  streamCategoryText.textContent = game
  const image = game ? gameArtByName.get(game.toLowerCase()) : ''
  if (image) {
    if (streamThumbImg.getAttribute('src') !== image) streamThumbImg.src = image
    streamThumbImg.alt = `${game} box art`
    streamThumbImg.hidden = false
  } else {
    streamThumbImg.hidden = true
    streamThumbImg.removeAttribute('src')
    streamThumbImg.alt = ''
  }
}"""
new_sync = """function syncStreamInfoFields(): void {
  const titleField = readmeHeroStreamTitle(relayStudioSettings.streamTitle)
  const categoryField = readmeHeroStreamCategory(relayStudioSettings.streamCategory)
  streamTitleText.textContent = titleField.text
  streamTitleText.dataset.placeholder = titleField.placeholder ? '1' : '0'
  streamCategoryText.textContent = categoryField.text
  streamCategoryText.dataset.placeholder = categoryField.placeholder ? '1' : '0'

  const game = categoryField.text
  const image =
    gameArtByName.get(game.toLowerCase()) ??
    (categoryField.placeholder ? README_HERO_STREAM_INFO.thumbImage : '')
  if (image) {
    if (streamThumbImg.getAttribute('src') !== image) streamThumbImg.src = image
    streamThumbImg.alt = `${game} box art`
    streamThumbImg.hidden = false
    streamThumb.dataset.placeholder = categoryField.placeholder ? '1' : '0'
  } else {
    streamThumbImg.hidden = true
    streamThumbImg.removeAttribute('src')
    streamThumbImg.alt = ''
    streamThumb.dataset.placeholder = '0'
  }
}"""
if old_sync in ts:
    ts = ts.replace(old_sync, new_sync, 1)
if "document.body.dataset.shell = 'makalight'" not in ts:
    ts = ts.replace(
        'if (isMakaLightShell()) {\n  enterStudioFromIntro()\n}',
        "if (isMakaLightShell()) {\n  document.body.dataset.shell = 'makalight'\n  enterStudioFromIntro()\n}",
        1,
    )
Path('src/renderer/app.ts').write_text(ts)

css = Path('src/renderer/app.css').read_text()
if '.program-label-dot' not in css:
    css = css.replace(
        '.program {\n  position: relative;\n  flex: 1;\n  min-height: 0;\n  display: grid;\n  place-items: center;\n  background:\n    radial-gradient(ellipse 100% 70% at 50% -20%, rgba(201, 162, 39, 0.08), transparent 55%),\n    #f6f3ec;\n  overflow: hidden;\n}',
        '.program {\n  position: relative;\n  flex: 1;\n  min-height: 0;\n  display: grid;\n  place-items: center;\n  background:\n    radial-gradient(ellipse 100% 70% at 50% -20%, rgba(201, 162, 39, 0.08), transparent 55%),\n    #f6f3ec;\n  overflow: hidden;\n  border-radius: 0.35rem;\n  box-shadow:\n    inset 0 0 0 1px rgba(201, 162, 39, 0.22),\n    0 1px 0 rgba(26, 20, 8, 0.04);\n}',
    )
    css = css.replace(
        '.program-label {\n  position: absolute;\n  top: 0.5rem;\n  left: 0.55rem;\n  z-index: 2;\n  font-family: var(--font-headline);\n  font-size: 0.62rem;\n  letter-spacing: 0.14em;\n  text-transform: uppercase;\n  background: rgba(26, 20, 8, 0.62);\n  color: #faf8f4;\n  border-radius: 999px;\n  padding: 0.3rem 0.6rem;\n  font-weight: 800;\n  backdrop-filter: blur(6px);\n}',
        '.program-label {\n  position: absolute;\n  top: 0.5rem;\n  left: 0.55rem;\n  z-index: 2;\n  display: inline-flex;\n  align-items: center;\n  gap: 0.32rem;\n  font-family: var(--font-headline);\n  font-size: 0.62rem;\n  letter-spacing: 0.14em;\n  text-transform: uppercase;\n  background: rgba(26, 20, 8, 0.72);\n  color: #faf8f4;\n  border-radius: 999px;\n  padding: 0.3rem 0.62rem;\n  font-weight: 800;\n  backdrop-filter: blur(6px);\n  box-shadow: 0 2px 10px rgba(26, 20, 8, 0.18);\n}\n\n.program-label-kicker {\n  font-weight: 800;\n}\n\n.program-label-dot {\n  color: #ffc40c;\n  font-weight: 800;\n  letter-spacing: 0;\n  line-height: 1;\n}',
    )
    css = css.replace(
        '.program-mode {\n  margin-left: 0.35rem;\n  color: #ffc40c;\n  opacity: 1;\n  font-weight: 800;\n}',
        '.program-mode {\n  margin-left: 0;\n  color: #ffc40c;\n  opacity: 1;\n  font-weight: 800;\n  letter-spacing: 0.12em;\n}',
    )
    css = css.replace(
        '.stream-thumb-img[hidden],\n.stream-title:empty,\n.stream-category:empty {\n  display: none !important;\n}',
        '.stream-thumb-img[hidden] {\n  display: none !important;\n}',
    )
    css = css.replace(
        '.stream-category {\n  font-size: 0.7rem;\n  font-weight: 700;\n  color: var(--muted);\n}',
        ".stream-category {\n  font-size: 0.7rem;\n  font-weight: 700;\n  color: var(--muted);\n}\n\n.stream-title[data-placeholder='1'],\n.stream-category[data-placeholder='1'] {\n  color: #6b6256;\n}\n\n.stream-thumb[data-placeholder='1'] {\n  opacity: 0.92;\n}",
    )
Path('src/renderer/app.css').write_text(css)

p = Path('scripts/studio-wiring.test.ts')
text = p.read_text()
if 'readme-hero-parity' not in text:
    text = text.replace(
        "} from '../src/shared/studio-controls.ts'\n",
        "} from '../src/shared/studio-controls.ts'\nimport { README_HERO_STREAM_INFO, readmeHeroStreamTitle, readmeHeroStreamCategory } from '../src/shared/readme-hero-parity.ts'\n",
        1,
    )
    text = text.replace(
        "assert.equal(viewerStatusLabel(true, 12).text, 'Viewers: 12')\n\n",
        "assert.equal(viewerStatusLabel(true, 12).text, 'Viewers: 12')\nassert.equal(README_HERO_STREAM_INFO.title, 'Epic Fantasy Raids & Chill')\nassert.equal(readmeHeroStreamTitle('').placeholder, true)\n\n",
        1,
    )
    text = text.replace(
        'assert.match(wizardHtml, /id="stream-thumb-img"/)\n',
        'assert.match(wizardHtml, /id="stream-thumb-img"/)\nassert.match(wizardHtml, /program-label-dot/)\nassert.match(appTs, /readme-hero-parity/)\nassert.match(appTs, /isMakaLightShell/)\n',
        1,
    )
    p.write_text(text)