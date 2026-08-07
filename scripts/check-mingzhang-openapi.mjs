import { readFileSync } from 'node:fs'

const document = readFileSync(new URL('../docs/api/openapi.yaml', import.meta.url), 'utf8')
const required = [
  '/session/wechat:',
  '/session/refresh:',
  '/books:',
  '/books/{bookId}/transactions:',
  '/books/{bookId}/accounts:',
  '/books/{bookId}/home:',
  '/books/{bookId}/category-rules:',
  '/books/{bookId}/recurring-rules:',
  '/books/{bookId}/recognition/jobs:',
  '/books/{bookId}/imports:',
  '/profile/privacy-preferences:',
  '/profile/data-exports:',
  'ErrorEnvelope:',
]
for (const marker of required) {
  if (!document.includes(marker)) throw new Error(`OpenAPI contract is missing ${marker}`)
}
if (document.includes('\t')) throw new Error('OpenAPI contract must not contain tab indentation')
