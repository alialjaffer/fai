import { beforeEach, expect, it, vi } from 'vitest'
import type { Task } from '../../api/types'

const { toastErrorMock, suggestMutateMock, createTagMutateAsync, addTagMutateAsync } = vi.hoisted(
  () => ({
    toastErrorMock: vi.fn(),
    suggestMutateMock: vi.fn<
      (
        _arg: undefined,
        options: { onSuccess?: (result: { labels: string[] }) => void; onError?: (err: Error) => void },
      ) => void
    >(),
    createTagMutateAsync: vi.fn<() => Promise<{ id: number; name: string }>>(),
    addTagMutateAsync: vi.fn<(tagId: number) => Promise<void>>(),
  }),
)

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('sonner', () => ({
  toast: { error: toastErrorMock },
}))

vi.mock('../../api/hooks', () => ({
  useAIStatus: () => ({ data: { configured: true } }),
  useTags: () => ({ data: [{ id: 5, name: 'backend' }] }),
  useSuggestLabels: () => ({ mutate: suggestMutateMock, isPending: false }),
  useCreateTag: () => ({ mutateAsync: createTagMutateAsync }),
  useAddTaskTag: () => ({ mutateAsync: addTagMutateAsync }),
}))

import { LabelSuggestions } from './TaskDetail'
import { findElement, findElements, getText, mountComponent } from '@/test/hookHarness'

const task: Task = {
  id: 1,
  board_id: 1,
  column_id: 1,
  workspace_id: 1,
  ref_num: 1,
  ref: 'FAI-1',
  title: 'Ship API',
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
  suggestMutateMock.mockReset()
  createTagMutateAsync.mockReset()
  addTagMutateAsync.mockReset()
})

it('keeps a suggested label visible when attaching fails and dismisses it on success', async () => {
  suggestMutateMock.mockImplementation((_arg, options) => {
    options.onSuccess?.({ labels: ['backend'] })
  })

  const mounted = mountComponent(() => LabelSuggestions({ task }))

  const suggestBtn = findElement(
    mounted.getTree(),
    (el) =>
      getText(el.props.children).includes('Suggest labels') &&
      typeof el.props.onClick === 'function',
  )
  ;(suggestBtn.props.onClick as () => void)()
  mounted.rerender()

  addTagMutateAsync.mockRejectedValueOnce(new Error('attach failed'))
  const acceptBtn = findElement(
    mounted.getTree(),
    (el) => el.props['aria-label'] === 'Accept backend',
  )
  ;(acceptBtn.props.onClick as () => void)()
  await vi.waitFor(() => {
    expect(toastErrorMock).toHaveBeenCalledWith('attach failed')
  })
  mounted.rerender()
  expect(
    findElements(mounted.getTree(), (el) => el.props['aria-label'] === 'Accept backend'),
  ).toHaveLength(1)

  addTagMutateAsync.mockResolvedValueOnce(undefined)
  const retryAcceptBtn = findElement(
    mounted.getTree(),
    (el) => el.props['aria-label'] === 'Accept backend',
  )
  ;(retryAcceptBtn.props.onClick as () => void)()
  await vi.waitFor(() => {
    mounted.rerender()
    expect(
      findElements(mounted.getTree(), (el) => el.props['aria-label'] === 'Accept backend'),
    ).toHaveLength(0)
  })

  mounted.unmount()
})
