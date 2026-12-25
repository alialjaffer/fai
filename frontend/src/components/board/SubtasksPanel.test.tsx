import { beforeEach, expect, it, vi } from 'vitest'
import type { Task } from '../../api/types'

const { toastErrorMock, createMutateMock } = vi.hoisted(() => ({
  toastErrorMock: vi.fn(),
  createMutateMock: vi.fn<
    (
      payload: Record<string, unknown>,
      options: { onSuccess?: () => void; onError?: (error: Error) => void },
    ) => void
  >(),
}))

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('sonner', () => ({
  toast: { error: toastErrorMock },
}))

vi.mock('../../api/hooks', () => ({
  useSubtasks: () => ({ data: [] }),
  useColumns: () => ({ data: [{ id: 1, board_id: 1, name: 'Open', position: 0, is_done: false }] }),
  useCreateSubtask: () => ({ mutate: createMutateMock, isPending: false }),
  useMoveTask: () => ({ mutate: vi.fn() }),
}))

import { SubtasksPanel } from './SubtasksPanel'
import { findElement, getText, mountComponent } from '@/test/hookHarness'

const task: Task = {
  id: 1,
  board_id: 1,
  column_id: 1,
  workspace_id: 1,
  ref_num: 1,
  ref: 'FAI-1',
  title: 'Parent task',
  description_md: '',
  priority: 'medium',
  due_date: null,
  position: 0,
  parent_task_id: null,
  kind: 'task',
  meeting_outcome_id: null,
  completed_at: null,
  archived: false,
  created_by_fai: false,
  repeat: null,
  tags: [],
  created_at: '2026-12-25T10:00:00Z',
  updated_at: '2026-12-25T10:00:00Z',
}

beforeEach(() => {
  toastErrorMock.mockClear()
  createMutateMock.mockReset()
})

it('keeps the typed subtask title when creation fails and clears it on success', () => {
  const mounted = mountComponent(() => SubtasksPanel({ task }))

  let input = findElement(mounted.getTree(), (el) => el.props['aria-label'] === 'New step title')
  ;(input.props.onChange as (event: { target: { value: string } }) => void)({
    target: { value: 'Keep me' },
  })
  mounted.rerender()

  createMutateMock.mockImplementationOnce((_payload, options) => {
    options.onError?.(new Error('network error'))
  })
  let addBtn = findElement(
    mounted.getTree(),
    (el) => getText(el.props.children) === 'Add' && typeof el.props.onClick === 'function',
  )
  ;(addBtn.props.onClick as () => void)()
  mounted.rerender()

  input = findElement(mounted.getTree(), (el) => el.props['aria-label'] === 'New step title')
  expect(toastErrorMock).toHaveBeenCalledWith('network error')
  expect(input.props.value).toBe('Keep me')

  createMutateMock.mockImplementationOnce((_payload, options) => {
    options.onSuccess?.()
  })
  addBtn = findElement(
    mounted.getTree(),
    (el) => getText(el.props.children) === 'Add' && typeof el.props.onClick === 'function',
  )
  ;(addBtn.props.onClick as () => void)()
  mounted.rerender()

  input = findElement(mounted.getTree(), (el) => el.props['aria-label'] === 'New step title')
  expect(input.props.value).toBe('')

  mounted.unmount()
})
