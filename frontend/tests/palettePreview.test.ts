import { readFileSync } from 'node:fs'
import path from 'node:path'
import vm from 'node:vm'
import { expect, it } from 'vitest'

it('shows the full task count per column in the palette preview mini board', () => {
  const htmlPath = path.resolve(import.meta.dirname, '../../brand/palette-preview.html')
  const html = readFileSync(htmlPath, 'utf8')
  const match = html.match(/<script>([\s\S]*)<\/script>/)
  if (!match) throw new Error('Could not find inline script in brand/palette-preview.html')

  const noop = () => {}
  const stubElement = {
    innerHTML: '',
    textContent: '',
    classList: { toggle: noop, add: noop, remove: noop },
    addEventListener: noop,
    setAttribute: noop,
    querySelectorAll: () => [],
    closest: () => null,
  }
  const sandbox = {
    document: {
      getElementById: () => stubElement,
      querySelector: () => stubElement,
      querySelectorAll: () => [],
      documentElement: { setAttribute: noop, classList: { toggle: noop } },
      body: stubElement,
      addEventListener: noop,
    },
    window: {
      location: { search: '' },
      history: { replaceState: noop },
      addEventListener: noop,
    },
    URLSearchParams,
    navigator: { clipboard: { writeText: async () => {} } },
    console,
    setTimeout,
    clearTimeout,
    result: { markup: '', expected: {} as Record<string, number> },
  }
  vm.createContext(sandbox)
  vm.runInContext(
    `${match[1]}
result.markup = miniMarkup(PALETTES[0], 'light');
result.expected = {
  'To do': TASKS.filter((task) => task.column === 'todo').length,
  'Doing': TASKS.filter((task) => task.column === 'doing').length,
  'Done': TASKS.filter((task) => task.column === 'done').length,
};`,
    sandbox,
  )

  const counts: Record<string, number> = {}
  for (const [, name, count] of sandbox.result.markup.matchAll(
    /<div class="mini-colhead"><span>([^<]+)<\/span><span>(\d+)<\/span><\/div>/g,
  )) {
    counts[name] = Number(count)
  }

  expect(sandbox.result.expected['To do']).toBeGreaterThan(2)
  expect(sandbox.result.expected['Doing']).toBeGreaterThan(2)
  expect(counts).toEqual(sandbox.result.expected)
})
