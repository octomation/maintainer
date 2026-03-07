import { portable } from './markdown.mjs'
import { readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { parse } from 'parse5'
import { siteUrl } from '../site.mjs'

if (process.env.TARGET !== 'static') process.exit(0)

const read = file => readFileSync(file, 'utf8')
const put = (path, value) => writeFileSync('dist/' + path, value)
const json = value => JSON.stringify(value, null, 2) + '\n'
const href = path => new URL(path, siteUrl).href
const xml = text => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
const attr = (node, key) => node.attrs?.find(a => a.name === key)?.value
const text = node => node.value ?? node.childNodes.map(text).join('')
function* elements(node) {
  if (node.tagName) yield node
  for (const child of node.childNodes ?? []) yield* elements(child)
}

const pages = []
for (const file of readdirSync('content', { recursive: true }).sort()) {
  if (!/\.mdx?$/.test(file)) continue
  const route = file.replace(/\.mdx?$/, '').replace(/(^|\/)index$/, '$1').replace(/([^/])$/, '$1/')
  const nodes = [...elements(parse(read('dist/' + route + 'index.html')))]
  const data = JSON.parse(text(nodes.find(n => attr(n, 'type') === 'application/ld+json')))
  const title = data.headline || text(nodes.find(n => n.tagName === 'title')).split(' · ')[0]
  const page = {
    $schema: href('page.schema.json'), title, description: data.description,
    url: href(route), markdown: href(route + 'index.md'),
  }
  if (data.version) {
    page.version = data.version
    page.note_date = data.datePublished
  }
  if (route === 'quickstart/') {
    const section = read('content/' + file).split('\n## When to stop\n')[1]?.split('\n## ')[0]
    page.stop_if = section?.split('\n').filter(s => s.startsWith('- ')).map(s =>
      s.slice(2).replace(/\[([^\]]+)\]\([^)]+\)/g, '$1'))
    if (!page.stop_if?.length) throw Error('Missing quickstart stop conditions')
  }
  pages.push({ file, route, page })
}
const stable = pages.map(p => p.page).filter(p => p.version && !p.version.includes('-'))
  .sort((a, b) => b.version.localeCompare(a.version, 'en', { numeric: true }))
const entry = p => '- [' + p.title + '](' + p.markdown + ') — ' + p.description
const guides = pages.filter(p => !p.page.version && p.route).map(p => entry(p.page)).join('\n')
const notes = stable.map(entry).join('\n')
const home = pages.find(p => !p.route).page
for (const { route, file, page } of pages) {
  let body
  if (!route) {
    body = ['[Latest release](' + stable[0].markdown + ')',
      '[Source](https://github.com/octomation/maintainer)', '## Guides', guides].join('\n\n')
  } else if (route === 'changelog/') {
    body = notes
  } else {
    body = read('content/' + file).replace(/^---\n[\s\S]*?\n---\n/, '').trim()
    body = portable(body, siteUrl, page.url)
  }
  const meta = ['# ' + page.title, page.description, '[HTML](' + page.url + ')']
  if (page.version) meta.push('Note date: ' + page.note_date)
  body = body.replace(/^# .+\n/, '').trim()
  put(route + 'index.md', meta.join('\n\n') + '\n\n' + body + '\n')
  put(route + 'index.json', json(page))
}
put('llms.txt', ['# maintainer', '> ' + home.description, entry(home), '## Guides', guides,
  '## Releases', notes].join('\n\n') + '\n')
put('robots.txt', 'User-agent: *\nAllow: /\nSitemap: ' + href('sitemap.xml') + '\n')
put('sitemap.xml', `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${pages.map(({ page }) => '  <url><loc>' + xml(page.url) + '</loc></url>').join('\n')}
</urlset>
`)
put('feed.xml', `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel>
<title>maintainer releases</title><link>${xml(href('changelog/'))}</link>
<description>Stable release notes for maintainer</description>
${stable.map(p => `<item><title>${xml(p.title)}</title><link>${xml(p.url)}</link>
<guid>${xml(p.url)}</guid><pubDate>${new Date(p.note_date).toUTCString()}</pubDate>
<description>${xml(p.description)}</description></item>`).join('\n')}
</channel></rss>
`)
