type HookCleanup = void | (() => void)

type EffectSlot = {
  kind: 'effect'
  deps: readonly unknown[] | undefined
  cleanup: HookCleanup
}

type StateSlot = {
  kind: 'state'
  value: unknown
}

type RefSlot = {
  kind: 'ref'
  ref: { current: unknown }
}

type MemoSlot = {
  kind: 'memo'
  deps: readonly unknown[] | undefined
  value: unknown
}

type Slot = StateSlot | RefSlot | MemoSlot | EffectSlot

type PendingEffect = {
  slot: EffectSlot
  fn: () => HookCleanup
  deps: readonly unknown[] | undefined
}

type Harness = {
  slots: Slot[]
  index: number
  dirty: boolean
  pendingEffects: PendingEffect[]
}

function depsEqual(
  prev: readonly unknown[] | undefined,
  next: readonly unknown[] | undefined,
): boolean {
  if (!prev || !next || prev.length !== next.length) return false
  for (let i = 0; i < prev.length; i++) {
    if (!Object.is(prev[i], next[i])) return false
  }
  return true
}

let activeHarness: Harness | null = null

export function createReactHookMocks() {
  return {
    useState<T>(initial: T | (() => T)): [T, (next: T | ((prev: T) => T)) => void] {
      const h = activeHarness
      if (!h) throw new Error('useState called outside mountComponent')
      const idx = h.index++
      if (idx >= h.slots.length) {
        const value = typeof initial === 'function' ? (initial as () => T)() : initial
        h.slots.push({ kind: 'state', value })
      }
      const slot = h.slots[idx] as StateSlot
      const setState = (next: T | ((prev: T) => T)) => {
        const value =
          typeof next === 'function' ? (next as (prev: T) => T)(slot.value as T) : next
        if (!Object.is(slot.value, value)) {
          slot.value = value
          h.dirty = true
        }
      }
      return [slot.value as T, setState]
    },
    useRef<T>(initial: T): { current: T } {
      const h = activeHarness
      if (!h) throw new Error('useRef called outside mountComponent')
      const idx = h.index++
      if (idx >= h.slots.length) {
        h.slots.push({ kind: 'ref', ref: { current: initial } })
      }
      return (h.slots[idx] as RefSlot).ref as { current: T }
    },
    useMemo<T>(factory: () => T, deps: readonly unknown[]): T {
      const h = activeHarness
      if (!h) throw new Error('useMemo called outside mountComponent')
      const idx = h.index++
      if (idx >= h.slots.length) {
        const value = factory()
        h.slots.push({ kind: 'memo', deps, value })
        return value
      }
      const slot = h.slots[idx] as MemoSlot
      if (!depsEqual(slot.deps, deps)) {
        slot.value = factory()
        slot.deps = deps
      }
      return slot.value as T
    },
    useCallback<T extends (...args: never[]) => unknown>(fn: T, deps: readonly unknown[]): T {
      const h = activeHarness
      if (!h) throw new Error('useCallback called outside mountComponent')
      const idx = h.index++
      if (idx >= h.slots.length) {
        h.slots.push({ kind: 'memo', deps, value: fn })
        return fn
      }
      const slot = h.slots[idx] as MemoSlot
      if (!depsEqual(slot.deps, deps)) {
        slot.value = fn
        slot.deps = deps
      }
      return slot.value as T
    },
    useEffect(fn: () => HookCleanup, deps?: readonly unknown[]) {
      const h = activeHarness
      if (!h) throw new Error('useEffect called outside mountComponent')
      const idx = h.index++
      if (idx >= h.slots.length) {
        const slot: EffectSlot = { kind: 'effect', deps: undefined, cleanup: undefined }
        h.slots.push(slot)
        h.pendingEffects.push({ slot, fn, deps })
        return
      }
      const slot = h.slots[idx] as EffectSlot
      if (!depsEqual(slot.deps, deps)) {
        h.pendingEffects.push({ slot, fn, deps })
      }
    },
  }
}

export function mountComponent<T>(renderFn: () => T) {
  const harness: Harness = {
    slots: [],
    index: 0,
    dirty: false,
    pendingEffects: [],
  }
  let tree!: T

  function runEffects() {
    const queue = harness.pendingEffects
    harness.pendingEffects = []
    for (const item of queue) {
      if (typeof item.slot.cleanup === 'function') {
        item.slot.cleanup()
      }
      item.slot.deps = item.deps
      item.slot.cleanup = item.fn()
    }
  }

  function render() {
    let iterations = 0
    do {
      if (++iterations > 20) {
        throw new Error('render loop exceeded 20 iterations')
      }
      harness.dirty = false
      harness.index = 0
      const prev = activeHarness
      activeHarness = harness
      try {
        tree = renderFn()
      } finally {
        activeHarness = prev
      }
      runEffects()
    } while (harness.dirty)
    return tree
  }

  function unmount() {
    for (const slot of harness.slots) {
      if (slot.kind === 'effect' && typeof slot.cleanup === 'function') {
        slot.cleanup()
        slot.cleanup = undefined
      }
    }
  }

  render()
  return {
    getTree: () => tree,
    rerender: render,
    unmount,
  }
}

export type ElementNode = {
  type: unknown
  props: Record<string, unknown>
}

export function isElementNode(node: unknown): node is ElementNode {
  return typeof node === 'object' && node !== null && 'props' in node && 'type' in node
}

export function getText(node: unknown): string {
  if (typeof node === 'string' || typeof node === 'number') return String(node)
  if (Array.isArray(node)) return node.map(getText).join('')
  if (isElementNode(node)) return getText(node.props.children)
  return ''
}

export function findElements(
  node: unknown,
  predicate: (element: ElementNode) => boolean,
): ElementNode[] {
  const results: ElementNode[] = []
  function visit(current: unknown) {
    if (Array.isArray(current)) {
      for (const item of current) visit(item)
      return
    }
    if (!isElementNode(current)) return
    if (predicate(current)) results.push(current)
    visit(current.props.children)
  }
  visit(node)
  return results
}

export function findElement(
  node: unknown,
  predicate: (element: ElementNode) => boolean,
): ElementNode {
  const found = findElements(node, predicate)[0]
  if (!found) {
    throw new Error('Expected matching element in rendered tree')
  }
  return found
}
