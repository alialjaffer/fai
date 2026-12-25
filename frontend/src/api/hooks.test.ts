import { environmentManager, QueryClient, QueryObserver } from '@tanstack/react-query'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { runningTimeOptions } from './hooks'

beforeEach(() => {
  vi.useFakeTimers()
  environmentManager.setIsServer(() => false)
})

afterEach(() => {
  environmentManager.setIsServer(() => true)
  vi.useRealTimers()
})

async function countRunningTimeFetches(data: unknown) {
  let calls = 0
  const options = {
    ...runningTimeOptions(),
    queryFn: async () => {
      calls++
      return data
    },
  }
  const observer = new QueryObserver(new QueryClient(), options)
  const unsubscribe = observer.subscribe(() => {})
  await vi.advanceTimersByTimeAsync(0)
  // useQuery calls setOptions on every render, which recomputes a data-dependent interval.
  observer.setOptions(options)
  await vi.advanceTimersByTimeAsync(5 * 60_000)
  unsubscribe()
  return calls
}

it('does not poll /time/running while no timer runs', async () => {
  expect(await countRunningTimeFetches(null)).toBe(1)
})

it('polls /time/running every 30 seconds while a timer runs', async () => {
  expect(await countRunningTimeFetches({ id: 1 })).toBe(11)
})
