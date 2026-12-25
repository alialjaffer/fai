import { QueryObserver, focusManager } from '@tanstack/react-query'
import { afterEach, expect, it } from 'vitest'
import { createQueryClient } from './queryClient'

afterEach(() => focusManager.setFocused(undefined))

const wait = () => new Promise((resolve) => setTimeout(resolve, 20))

it('does not refetch active queries on window focus while their data is fresh', async () => {
  const client = createQueryClient()
  client.mount()
  const fetches = Array.from({ length: 10 }, () => 0)
  const unsubscribes = fetches.map((_, i) =>
    new QueryObserver(client, {
      queryKey: ['query', i],
      queryFn: async () => ++fetches[i],
    }).subscribe(() => {}),
  )
  await wait()
  focusManager.setFocused(false)
  focusManager.setFocused(true)
  await wait()
  unsubscribes.forEach((unsubscribe) => unsubscribe())
  expect(fetches.reduce((sum, count) => sum + count, 0)).toBe(10)
})

it('keeps query data fresh for 30 seconds by default', () => {
  expect(createQueryClient().getDefaultOptions().queries?.staleTime).toBe(30_000)
})
