import { destinations } from './markdown.mjs'
import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { parse } from 'parse5'
import Ajv from 'ajv'
import { siteUrl } from '../site.mjs'

if (process.env.TARGET !== 'static') process.exit(0)

const read = file => readFileSync('dist/' + file, 'utf8')
const schema = new Ajv().compile(JSON.parse(read('page.schema.json')))
const guides = JSON.parse(readFileSync('../.github/hugs.json', 'utf8')).guides
const index = read('llms.txt')
const sitemap = read('sitemap.xml')
const feed = read('feed.xml')
const origin = new URL(siteUrl).origin
const ids = new Map()
const targets = []
const text = n => n.value ?? n.childNodes.map(text).join('')
function* tags(n) {
  if (n.tagName) yield [n, Object.fromEntries(n.attrs.map(a => [a.name, a.value]))]
  for (const child of n.childNodes ?? []) yield* tags(child)
}
function links(md, url) {
  for (const node of destinations(md)) targets.push([url, node.url])
}

assert(read('robots.txt').includes('Sitemap: ' + siteUrl + 'sitemap.xml'))
links(index, siteUrl)
for (const file of readdirSync('dist', { recursive: true })) {
  if (!/(^|\/)index\.html$/.test(file) || /^(404|_not-found)\//.test(file)) continue
  const path = file.slice(0, -'index.html'.length)
  const url = siteUrl + path
  const page = JSON.parse(read(path + 'index.json'))
  const md = read(path + 'index.md')
  const nodes = [...tags(parse(read(file)))]
  const find = fn => nodes.find(([n, a]) => fn(n, a))
  const link = (rel, type) => find((n, a) => a.rel === rel && (!type || a.type === type))?.[1].href
  const data = JSON.parse(text(find((n, a) => a.type === 'application/ld+json')[0]))
  assert(schema(page), JSON.stringify(schema.errors))
  assert.equal(page.url, url)
  assert.equal(data.url, url)
  assert.equal(link('canonical'), url)
  assert.equal(page.markdown, url + 'index.md')
  assert.equal(page.$schema, siteUrl + 'page.schema.json')
  assert.equal(link('alternate', 'text/markdown'), page.markdown)
  assert.equal(link('alternate', 'application/json'), url + 'index.json')
  assert.equal(link('alternate', 'application/rss+xml'), siteUrl + 'feed.xml')
  assert.equal(link('describedby'), siteUrl + 'llms.txt')
  assert.equal(page.description, find((n, a) => a.name === 'description')[1].content)
  assert(text(find(n => n.tagName === 'title')[0]).startsWith(page.title), url)
  assert(md.startsWith('# ' + page.title + '\n\n' + page.description), url)
  assert(sitemap.includes('<loc>' + url + '</loc>'), url)
  if (!page.version?.includes('-')) assert(index.includes('](' + page.markdown + ')'), url)
  if (path.startsWith('changelog/v')) {
    assert.equal(page.version, path.split('/')[1])
    assert.equal(page.version, data.version)
    assert.equal(page.note_date, data.datePublished)
    assert.equal(find(n => n.tagName === 'time')[1].datetime, page.note_date)
    assert(md.includes('Note date: ' + page.note_date))
    const item = feed.split('<item>').slice(1).find(row => row.includes('<guid>' + url + '</guid>'))
    assert.equal(Boolean(item), !page.version.includes('-'), url)
    if (item) {
      assert(item.includes('<link>' + url + '</link>'), url)
      assert(item.includes('<pubDate>' + new Date(page.note_date).toUTCString() + '</pubDate>'), url)
    }
    assert.equal(new Date(page.note_date).toISOString().slice(0, 10), page.note_date)
  }
  if (path === 'quickstart/') {
    assert(page.stop_if.length)
    const items = nodes.filter(([n]) => n.tagName === 'li').map(([n]) => text(n))
    for (const condition of page.stop_if) {
      assert(items.includes(condition), condition)
      assert(md.replace(/\[([^\]]+)\]\([^)]+\)/g, '$1').includes(condition), condition)
    }
  }
  links(md, url)
  ids.set(url, new Set(nodes.map(([, a]) => a.id)))
  for (const [n, a] of nodes) {
    if (n.tagName === 'a' && a.href) targets.push([url, a.href])
    if (n.tagName === 'img' && a.src) targets.push([url, a.src])
  }
}
for (const route of Object.values(guides)) assert(ids.has(siteUrl + route), route)
for (const [source, path] of targets) {
  const url = new URL(path, source)
  if (url.origin !== origin) continue
  const hash = decodeURIComponent(url.hash.slice(1))
  url.hash = url.search = ''
  const route = url.href.slice(siteUrl.length)
  const reason = source + ' → ' + path
  assert(url.href.startsWith(siteUrl) && existsSync('dist/' + (route.endsWith('/') || !route ? route + 'index.html' : route)), reason)
  if (hash) assert(ids.get(url.href)?.has(hash), reason)
}
console.log('Verified', ids.size, 'pages and', targets.length, 'link targets at', siteUrl)
