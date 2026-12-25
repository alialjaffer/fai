import { beforeEach, expect, it, vi } from 'vitest'
import type { ExtractedTask, MeetingOutcome } from '../../api/types'

const {
  toastErrorMock,
  toastSuccessMock,
  toastInfoMock,
  extractMutateAsync,
  createTaskMutateAsync,
} = vi.hoisted(() => ({
  toastErrorMock: vi.fn(),
  toastSuccessMock: vi.fn(),
  toastInfoMock: vi.fn(),
  extractMutateAsync: vi.fn<() => Promise<ExtractedTask[]>>(),
  createTaskMutateAsync: vi.fn<(payload: Record<string, unknown>) => Promise<{ id: number }>>(),
}))

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('sonner', () => ({
  toast: {
    error: toastErrorMock,
    success: toastSuccessMock,
    info: toastInfoMock,
  },
}))

vi.mock('../refs/useRefPicker', () => ({
  useRefPicker: () => ({
    handleChange: vi.fn(),
    handleKeyDown: vi.fn(),
    handleBlur: vi.fn(),
    sync: vi.fn(),
  }),
}))

vi.mock('../refs/RefPicker', () => ({
  RefPicker: () => null,
}))

vi.mock('../../api/hooks', () => ({
  useAIStatus: () => ({ data: { configured: true } }),
  useCreateMeetingOutcome: () => ({ mutateAsync: vi.fn() }),
  useUpdateMeetingOutcome: () => ({ mutateAsync: vi.fn() }),
  useExtractTasksFromOutcome: () => ({ mutateAsync: extractMutateAsync, isPending: false }),
  useCreateTaskFromOutcome: () => ({ mutateAsync: createTaskMutateAsync }),
}))

import { MeetingOutcomeForm } from './MeetingOutcomeForm'
import { findElement, getText, mountComponent } from '@/test/hookHarness'

const outcome: MeetingOutcome = {
  id: 7,
  occurred_on: '2026-12-25',
  title: 'Sprint retro',
  notes_md: 'Action items',
  ends_at: null,
  workspace_id: 1,
  outcome_prompt_sent: false,
  calendar_source_id: null,
  event_uid: '',
  event_title: '',
  event_url: '',
  created_at: '2026-12-25T10:00:00Z',
}

beforeEach(() => {
  toastErrorMock.mockClear()
  toastSuccessMock.mockClear()
  toastInfoMock.mockClear()
  extractMutateAsync.mockReset()
  createTaskMutateAsync.mockReset()
})

it('creates selected tasks in parallel and reuses the meeting arc on retry', async () => {
  extractMutateAsync.mockResolvedValue([
    { title: 'Task A', suggested_done: false, due_date: null, steps: [] },
    { title: 'Task B', suggested_done: false, due_date: null, steps: [] },
  ])

  let resolveTaskA!: (value: { id: number }) => void
  let rejectTaskB!: (reason: Error) => void
  let taskACalls = 0
  let taskBCalls = 0
  const taskStarted: string[] = []

  createTaskMutateAsync.mockImplementation((payload) => {
    if (payload.kind === 'arc') {
      return Promise.resolve({ id: 99 })
    }
    taskStarted.push(String(payload.title))
    if (payload.title === 'Task A') {
      taskACalls++
      return new Promise<{ id: number }>((resolve) => {
        resolveTaskA = resolve
      })
    }
    taskBCalls++
    if (taskBCalls === 1) {
      return new Promise<{ id: number }>((_resolve, reject) => {
        rejectTaskB = reject
      })
    }
    return Promise.resolve({ id: 102 })
  })

  const mounted = mountComponent(() =>
    MeetingOutcomeForm({
      outcome,
      occurredOn: outcome.occurred_on,
      boardId: 1,
      onClose: vi.fn(),
    }),
  )

  const generateBtn = findElement(
    mounted.getTree(),
    (el) =>
      getText(el.props.children).includes('Generate tasks from notes') &&
      typeof el.props.onClick === 'function',
  )
  ;(generateBtn.props.onClick as () => void)()
  await vi.waitFor(() => {
    mounted.rerender()
    expect(getText(mounted.getTree())).toContain('Add selected tasks')
  })

  const addBtn = findElement(
    mounted.getTree(),
    (el) =>
      getText(el.props.children).includes('Add selected tasks') &&
      typeof el.props.onClick === 'function',
  )
  ;(addBtn.props.onClick as () => void)()

  // Wait for the arc creation promise microtask so both task mutations fire.
  await vi.waitFor(() => {
    expect(taskStarted).toEqual(['Task A', 'Task B'])
  })

  resolveTaskA({ id: 101 })
  rejectTaskB(new Error('Task B failed'))
  await vi.waitFor(() => {
    expect(toastErrorMock).toHaveBeenCalledWith('Task B failed')
  })
  mounted.rerender()

  expect(taskACalls).toBe(1)
  expect(getText(mounted.getTree())).not.toContain('Task A')
  expect(getText(mounted.getTree())).toContain('Task B')

  const retryBtn = findElement(
    mounted.getTree(),
    (el) =>
      getText(el.props.children).includes('Add selected tasks') &&
      typeof el.props.onClick === 'function',
  )
  ;(retryBtn.props.onClick as () => void)()
  await vi.waitFor(() => {
    expect(toastSuccessMock).toHaveBeenCalledTimes(1)
  })
  mounted.rerender()

  const arcCalls = createTaskMutateAsync.mock.calls.filter(([payload]) => payload.kind === 'arc')
  expect(arcCalls).toHaveLength(1)
  expect(taskBCalls).toBe(2)
  const retryTaskCall = createTaskMutateAsync.mock.calls.findLast(
    ([payload]) => payload.title === 'Task B',
  )?.[0]
  expect(retryTaskCall?.parent_task_id).toBe(99)

  mounted.unmount()
})
