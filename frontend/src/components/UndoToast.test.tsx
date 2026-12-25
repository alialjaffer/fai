import { afterEach, beforeEach, expect, it, vi } from 'vitest'

const { dismissMock } = vi.hoisted(() => ({
  dismissMock: vi.fn(),
}))

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('sonner', () => ({
  toast: { dismiss: dismissMock },
}))

import { UndoToast } from './UndoToast'
import { findElement, mountComponent } from '@/test/hookHarness'

const originalDocument = globalThis.document

beforeEach(() => {
  vi.useFakeTimers()
  dismissMock.mockClear()
})

afterEach(() => {
  vi.useRealTimers()
  Object.defineProperty(globalThis, 'document', {
    value: originalDocument,
    configurable: true,
    writable: true,
  })
})

it('keeps the undo toast open when the mouse leaves while a button inside has focus', () => {
  const focusButton = {} as Element
  const container = {
    contains: (target: unknown) => target === focusButton,
  } as unknown as HTMLElement

  const fakeDocument = {
    body: {} as Element,
    activeElement: focusButton,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
  }
  Object.defineProperty(globalThis, 'document', {
    value: fakeDocument,
    configurable: true,
    writable: true,
  })

  const mounted = mountComponent(() =>
    UndoToast({ toastId: 'undo-1', message: 'Task deleted', onUndo: vi.fn() }),
  )

  const root = findElement(mounted.getTree(), (el) => el.props.role === 'status')
  ;(root.props.onMouseEnter as () => void)()
  vi.advanceTimersByTime(4_000)

  ;(root.props.onMouseLeave as (event: { currentTarget: HTMLElement }) => void)({
    currentTarget: container,
  })
  vi.advanceTimersByTime(10_000)
  expect(dismissMock).not.toHaveBeenCalled()

  fakeDocument.activeElement = fakeDocument.body
  ;(root.props.onBlur as (event: { currentTarget: HTMLElement; relatedTarget: null }) => void)({
    currentTarget: container,
    relatedTarget: null,
  })
  vi.advanceTimersByTime(8_000)
  expect(dismissMock).toHaveBeenCalledWith('undo-1')

  mounted.unmount()
})
