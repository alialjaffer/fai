import { afterEach, beforeEach, expect, it, vi } from 'vitest'

let saveCalls = 0
let saveInFlight = false
const stableSaveNote = vi.fn(() => {
  saveCalls++
  saveInFlight = true
})

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('react-router-dom', () => ({
  useParams: () => ({ id: '42' }),
  useNavigate: () => vi.fn(),
}))

vi.mock('next-themes', () => ({
  useTheme: () => ({ resolvedTheme: 'light' }),
}))

vi.mock('sonner', () => ({
  toast: { error: vi.fn() },
}))

vi.mock('../components/refs/useRefPicker', () => ({
  useRefPicker: () => ({
    handleChange: vi.fn(),
    handleKeyDown: vi.fn(),
    handleBlur: vi.fn(),
    sync: vi.fn(),
  }),
}))

vi.mock('../components/refs/RefPicker', () => ({
  RefPicker: () => null,
}))

vi.mock('../components/AttachmentsPanel', () => ({
  AttachmentsPanel: () => null,
}))

vi.mock('../components/notes/NoteAIPanel', () => ({
  NoteAIPanel: () => null,
}))

vi.mock('../components/MarkdownRenderer', () => ({
  MarkdownRenderer: () => null,
}))

vi.mock('@/components/LazyMDEditor', () => ({
  LazyMDEditor: () => null,
}))

vi.mock('../api/hooks', () => ({
  useNote: () => ({
    data: { note: { id: 42, title: 'Original', body_md: 'Hello' }, backlinks: [] },
  }),
  // Mirror TanStack Query returning a new mutation result object on every render.
  useUpdateNote: () => ({ mutate: stableSaveNote, isPending: saveInFlight }),
  useDeleteNote: () => ({ mutateAsync: vi.fn() }),
}))

import { NoteEditor } from './NoteEditor'
import { findElement, mountComponent } from '@/test/hookHarness'

const originalWindow = globalThis.window

beforeEach(() => {
  vi.useFakeTimers()
  saveCalls = 0
  saveInFlight = false
  stableSaveNote.mockClear()
  Object.defineProperty(globalThis, 'window', {
    value: { addEventListener: vi.fn(), removeEventListener: vi.fn() },
    configurable: true,
    writable: true,
  })
})

afterEach(() => {
  vi.useRealTimers()
  Object.defineProperty(globalThis, 'window', {
    value: originalWindow,
    configurable: true,
    writable: true,
  })
})

it('does not send a duplicate autosave when the mutation object changes while saving', () => {
  const mounted = mountComponent(() => NoteEditor())

  const titleInput = findElement(
    mounted.getTree(),
    (el) => el.props['aria-label'] === 'Note title',
  )
  ;(titleInput.props.onChange as (event: { target: { value: string } }) => void)({
    target: { value: 'Edited title' },
  })
  mounted.rerender()

  vi.advanceTimersByTime(700)
  expect(saveCalls).toBe(1)

  // Re-render while the first save is still in flight; useUpdateNote returns a new wrapper object.
  mounted.rerender()
  vi.advanceTimersByTime(2_000)

  expect(saveCalls).toBe(1)
  mounted.unmount()
})
