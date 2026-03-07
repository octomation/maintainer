import { fromMarkdown } from 'mdast-util-from-markdown'

// Work on destination offsets, leaving code examples and Markdown formatting intact.
export function destinations(markdown) {
  const links = []
  function visit(node) {
    if (['link', 'image', 'definition'].includes(node.type)) {
      links.push(node)
    }
    for (const child of node.children ?? []) visit(child)
  }
  visit(fromMarkdown(markdown))
  return links
}

export function portable(markdown, site, page) {
  const edits = []
  for (const node of destinations(markdown)) {
    const path = node.url
    if (!path.startsWith('/') && !path.startsWith('#')) continue
    const { start, end } = node.position
    const raw = markdown.slice(start.offset, end.offset)
    const at = node.type === 'definition' ? raw.indexOf(']:') : raw.lastIndexOf('](')
    const offset = raw.indexOf(path, at + 2)
    if (at < 0 || offset < 0) throw Error('Cannot locate Markdown destination: ' + raw)
    const url = path.startsWith('#') ? page + path : new URL(path.slice(1), site).href
    edits.push({ start: start.offset + offset, length: path.length, url })
  }
  for (const edit of edits.sort((a, b) => b.start - a.start)) {
    markdown = markdown.slice(0, edit.start) + edit.url + markdown.slice(edit.start + edit.length)
  }
  return markdown
}
