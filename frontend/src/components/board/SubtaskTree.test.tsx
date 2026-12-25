import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it, vi } from 'vitest'
import type { BoardColumn, Task } from '../../api/types'

let mockTasks: Task[] = []

vi.mock('../../api/hooks', () => ({
  useTasks: () => ({ data: mockTasks }),
}))

import { SubtaskTree } from './SubtaskTree'

function makeTask(overrides: Partial<Task> & Pick<Task, 'id' | 'title' | 'column_id'>): Task {
  return {
    board_id: 1,
    workspace_id: 1,
    ref_num: overrides.id,
    ref: `FAI-${overrides.id}`,
    description_md: '',
    priority: 'medium',
    due_date: null,
    position: 0,
    parent_task_id: 100,
    kind: 'step',
    meeting_outcome_id: null,
    completed_at: null,
    archived: false,
    created_by_fai: false,
    repeat: null,
    tags: [],
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
    ...overrides,
  }
}

it('marks subtasks done when they sit in any done column, not only the first', () => {
  const columns: BoardColumn[] = [
    { id: 1, board_id: 1, name: 'Open', position: 0, is_done: false, created_at: '2026-12-01T00:00:00Z' },
    { id: 2, board_id: 1, name: 'Done', position: 1, is_done: true, created_at: '2026-12-01T00:00:00Z' },
    { id: 3, board_id: 1, name: 'Shipped', position: 2, is_done: true, created_at: '2026-12-01T00:00:00Z' },
  ]
  mockTasks = [
    makeTask({ id: 10, title: 'Open step', column_id: 1, created_at: '2026-12-01T00:00:01Z' }),
    makeTask({ id: 11, title: 'Shipped step', column_id: 3, created_at: '2026-12-01T00:00:02Z' }),
  ]

  const html = renderToStaticMarkup(
    <SubtaskTree parentId={100} boardId={1} columns={columns} />,
  )

  expect(html).toContain('Open step')
  expect(html).toContain('Shipped step')
  expect(html).toMatch(/line-through[^>]*>Shipped step</)
  expect(html).not.toMatch(/line-through[^>]*>Open step</)
})
