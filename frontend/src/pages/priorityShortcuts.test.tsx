import { afterEach, beforeEach, expect, it, vi } from 'vitest'

type HotkeyCall = {
  keys: string | readonly string[]
  handler: (event: KeyboardEvent) => void
}

const { registeredHotkeys, updateTaskMutate, noopMutation } = vi.hoisted(() => ({
  registeredHotkeys: [] as HotkeyCall[],
  updateTaskMutate: vi.fn(),
  noopMutation: () => ({ mutate: vi.fn(), mutateAsync: vi.fn(), isPending: false }),
}))

vi.mock('react', async () => {
  const actual = await vi.importActual<typeof import('react')>('react')
  const { createReactHookMocks } = await import('@/test/hookHarness')
  return { ...actual, ...createReactHookMocks() }
})

vi.mock('react-hotkeys-hook', () => ({
  useHotkeys: (keys: string | readonly string[], handler: (event: KeyboardEvent) => void) => {
    registeredHotkeys.push({ keys, handler })
  },
}))

vi.mock('react-router-dom', () => ({
  useNavigate: () => vi.fn(),
  useSearchParams: () => [new URLSearchParams(), vi.fn()],
}))

vi.mock('sonner', () => ({
  toast: { error: vi.fn(), success: vi.fn() },
}))

vi.mock('@dnd-kit/core', () => ({
  DndContext: ({ children }: { children: unknown }) => children,
  DragOverlay: ({ children }: { children: unknown }) => children,
  KeyboardSensor: function KeyboardSensor() {},
  PointerSensor: function PointerSensor() {},
  TouchSensor: function TouchSensor() {},
  closestCenter: vi.fn(),
  pointerWithin: vi.fn(() => []),
  useSensor: () => ({}),
  useSensors: () => [],
}))

vi.mock('@dnd-kit/sortable', () => ({
  SortableContext: ({ children }: { children: unknown }) => children,
  horizontalListSortingStrategy: {},
  sortableKeyboardCoordinates: vi.fn(),
}))

vi.mock('../components/layout/PageHeader', () => ({
  PageHeader: () => null,
}))
vi.mock('../components/board/BoardColumn', () => ({ BoardColumn: () => null }))
vi.mock('../components/board/BoardFilters', () => ({ BoardFilters: () => null }))
vi.mock('../components/board/BoardSwitcher', () => ({ BoardSwitcher: () => null }))
vi.mock('../components/board/RemindersColumn', () => ({ RemindersColumn: () => null }))
vi.mock('../components/board/TaskCard', () => ({ TaskCard: () => null }))
vi.mock('../components/board/BulkTaskBar', () => ({ BulkTaskBar: () => null }))
vi.mock('../components/board/TaskComposer', () => ({ TaskComposer: () => null }))
vi.mock('../components/board/TaskInlineEditor', () => ({ TaskInlineEditor: () => null }))
vi.mock('../components/FaiTaskIcon', () => ({ FaiTaskIcon: () => null }))
vi.mock('../components/TaskTypeIcon', () => ({ TaskTypeIcon: () => null }))
vi.mock('../components/StatusPill', () => ({ StatusPill: () => null }))
vi.mock('../components/TagChip', () => ({ TagChip: () => null }))
vi.mock('../components/board/RepeatPicker', () => ({ RepeatIndicator: () => null }))

vi.mock('../lib/labelFilter', () => ({
  useLabelFilter: () => [null, vi.fn()],
}))

vi.mock('../lib/useDebounced', () => ({
  useDebounced: <T,>(value: T) => value,
}))

vi.mock('../store/ui', () => ({
  useUIStore: (selector?: (state: Record<string, unknown>) => unknown) => {
    const state = {
      selectedBoardId: 1,
      setSelectedBoardId: vi.fn(),
      newTaskRequest: 0,
      clearNewTaskRequest: vi.fn(),
    }
    return selector ? selector(state) : state
  },
}))

vi.mock('../store/workspace', () => ({
  useWorkspaceStore: (selector: (state: { activeWorkspaceId: number }) => unknown) =>
    selector({ activeWorkspaceId: 1 }),
}))

vi.mock('../store/columnColors', () => ({
  columnColorCss: () => undefined,
  useColumnColors: () => ({ colors: {} }),
}))

vi.mock('../api/hooks', () => ({
  useBoards: () => ({ data: [{ id: 1, name: 'Main', workspace_id: 1, created_at: '2026-01-01T00:00:00Z' }] }),
  useColumns: () => ({ data: [{ id: 1, board_id: 1, name: 'Todo', position: 0, is_done: false, created_at: '2026-01-01T00:00:00Z' }] }),
  useTasks: () => ({ data: [] }),
  useTags: () => ({ data: [] }),
  useReminders: () => ({ data: [] }),
  useRunningTime: () => ({ data: null }),
  useAIStatus: () => ({ data: { configured: false } }),
  useJiraLinks: () => ({ data: [] }),
  useCreateBoard: noopMutation,
  useCreateColumn: noopMutation,
  useCreateTask: noopMutation,
  useCreateTag: noopMutation,
  useMoveTask: noopMutation,
  useReorderColumns: noopMutation,
  useDeleteTask: noopMutation,
  useRestoreTasks: noopMutation,
  useStartTime: noopMutation,
  useStopTime: noopMutation,
  useUpdateBoard: noopMutation,
  useUpdateColumn: noopMutation,
  useUpdateTask: () => ({ mutate: updateTaskMutate, mutateAsync: vi.fn(), isPending: false }),
  useBulkTaskActions: noopMutation,
  useSuggestLabelsBatch: noopMutation,
}))

import { Board } from './Board'
import { List } from './List'
import { getText, mountComponent } from '@/test/hookHarness'

const originalLocalStorage = globalThis.localStorage

beforeEach(() => {
  registeredHotkeys.length = 0
  updateTaskMutate.mockClear()
  Object.defineProperty(globalThis, 'localStorage', {
    value: {
      getItem: () => null,
      setItem: vi.fn(),
      removeItem: vi.fn(),
    },
    configurable: true,
    writable: true,
  })
})

afterEach(() => {
  Object.defineProperty(globalThis, 'localStorage', {
    value: originalLocalStorage,
    configurable: true,
    writable: true,
  })
})

function findPriorityHotkey() {
  return registeredHotkeys.find((call) => Array.isArray(call.keys) && call.keys.includes('1'))
}

function findShortcutToggle() {
  return registeredHotkeys.find((call) => call.keys === 'shift+slash')
}

it('Board binds priority shortcuts to 1-3 only and documents "1 to 3"', () => {
  const mounted = mountComponent(() => Board())
  const priority = findPriorityHotkey()
  expect.soft(priority?.keys).toEqual(['1', '2', '3'])

  const toggle = findShortcutToggle()
  expect(toggle).toBeDefined()
  toggle!.handler({} as KeyboardEvent)
  mounted.rerender()

  const text = getText(mounted.getTree())
  expect.soft(text).toContain('1 to 3')
  expect.soft(text).not.toContain('1 to 4')
  mounted.unmount()
})

it('List binds priority shortcuts to 1-3 only and documents "1 to 3"', () => {
  const mounted = mountComponent(() => List())
  const priority = findPriorityHotkey()
  expect.soft(priority?.keys).toEqual(['1', '2', '3'])

  const toggle = findShortcutToggle()
  expect(toggle).toBeDefined()
  toggle!.handler({} as KeyboardEvent)
  mounted.rerender()

  const text = getText(mounted.getTree())
  expect.soft(text).toContain('1 to 3')
  expect.soft(text).not.toContain('1 to 4')
  mounted.unmount()
})
