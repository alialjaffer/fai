import { beforeEach, expect, it, vi } from 'vitest'

let mockWorkspaceId = 1
let mockHistory: { role: 'user' | 'assistant'; content: string }[] | undefined = [
  { role: 'user', content: 'Workspace one message' },
]
const chatMutateAsync = vi.fn()

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('sonner', () => ({
  toast: { error: vi.fn(), success: vi.fn() },
}))

vi.mock('../store/workspace', () => ({
  useWorkspaceStore: (selector: (state: { activeWorkspaceId: number }) => number) =>
    selector({ activeWorkspaceId: mockWorkspaceId }),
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

vi.mock('../components/MarkdownRenderer', () => ({
  MarkdownRenderer: ({ source }: { source: string }) => source,
}))

vi.mock('../api/hooks', () => ({
  useAIStatus: () => ({ data: { configured: true } }),
  useChatHistory: () => ({ data: mockHistory }),
  useAIChat: () => ({ mutateAsync: chatMutateAsync, isPending: false }),
  useConfirmChatAction: () => ({ mutateAsync: vi.fn(), isPending: false }),
}))

import { Chat } from './Chat'
import { findElement, findElements, getText, mountComponent } from '@/test/hookHarness'

function messageSources(tree: unknown): string[] {
  return findElements(tree, (el) => typeof el.props.source === 'string').map((el) =>
    String(el.props.source),
  )
}

beforeEach(() => {
  mockWorkspaceId = 1
  mockHistory = [{ role: 'user', content: 'Workspace one message' }]
  chatMutateAsync.mockReset()
})

it('clears the transcript and pending action when the workspace changes', async () => {
  chatMutateAsync.mockResolvedValueOnce({
    reply: 'Confirm action?',
    pending: { type: 'batch', summary: 'Create task X', actions: [] },
  })

  const mounted = mountComponent(() => Chat())
  expect(messageSources(mounted.getTree())).toContain('Workspace one message')

  const input = findElement(
    mounted.getTree(),
    (el) => el.props['aria-label'] === 'Message',
  )
  ;(input.props.onChange as (event: { target: { value: string }; currentTarget: null }) => void)({
    target: { value: 'Make task X' },
    currentTarget: null,
  })
  mounted.rerender()

  const sendBtn = findElement(
    mounted.getTree(),
    (el) => getText(el.props.children).includes('Send') && typeof el.props.onClick === 'function',
  )
  ;(sendBtn.props.onClick as () => void)()
  await vi.waitFor(() => {
    mounted.rerender()
    expect(getText(mounted.getTree())).toContain('Create task X')
  })

  mockWorkspaceId = 2
  mockHistory = []
  mounted.rerender()

  expect(messageSources(mounted.getTree())).toEqual([])
  const text = getText(mounted.getTree())
  expect(text).toContain('No messages yet.')
  expect(text).not.toContain('Create task X')

  mounted.unmount()
})
