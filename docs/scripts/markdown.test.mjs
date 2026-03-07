import assert from 'node:assert/strict'
import test from 'node:test'
import { destinations, portable } from './markdown.mjs'

test('resolve guide links and images without changing examples', () => {
  const source = [
    '[guide](/agents/) [section](#install) ![image](/images/a.png)',
    '', '[ref]: /status/', '',
    '`[inline](/example/)`', '~~~md', '[link](/example/)', '~~~',
    '```', '![image](/missing.png)', '```',
  ].join('\n')
  const site = 'https://example.org/project/'
  const result = portable(source, site, site + 'guide/')
  assert.equal(result, source.replace('](/agents/', '](' + site + 'agents/')
    .replace('](#install', '](' + site + 'guide/#install')
    .replace('](/images/', '](' + site + 'images/').replace(': /status/', ': ' + site + 'status/'))
  assert.equal(destinations(result).length, 4)
})
