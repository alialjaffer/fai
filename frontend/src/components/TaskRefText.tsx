import { useSearchParams } from 'react-router-dom'
import { splitTaskRefs } from '../lib/taskrefs'
import { useResolveRefs } from '../api/hooks'

export function TaskRefText({ text }: { text: string }) {
  const [params, setParams] = useSearchParams()

  function openTask(id: number) {
    const next = new URLSearchParams(params)
    next.set('task', String(id))
    setParams(next, { replace: true })
  }

  return (
    <>
      {splitTaskRefs(text).map((part, index) =>
        part.ref ? (
          <TaskRefLink key={index} taskRef={part.ref} onOpen={openTask}>
            {part.ref}
          </TaskRefLink>
        ) : (
          <span key={index}>{part.text}</span>
        ),
      )}
    </>
  )
}

export function TaskRefLink({
  taskRef,
  onOpen,
  children,
}: {
  taskRef: string
  onOpen: (id: number) => void
  children: React.ReactNode
}) {
  const { data, isFetching } = useResolveRefs(taskRef)
  const number = Number(taskRef.split('-')[1])
  const match =
    data?.find((item) => item.ref.toLowerCase() === taskRef.toLowerCase()) ??
    data?.find((item) => item.ref_num === number)

  if (!match) {
    return (
      <span
        className={isFetching ? undefined : 'underline decoration-dotted'}
        title={isFetching ? undefined : `No task matches ${taskRef}`}
      >
        {children}
      </span>
    )
  }

  return (
    <a
      className="text-primary underline"
      href="#"
      title={match.title}
      onClick={(e) => {
        e.preventDefault()
        onOpen(match.id)
      }}
    >
      {children}
    </a>
  )
}
