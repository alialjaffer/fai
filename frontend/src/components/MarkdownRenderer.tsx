import { useNavigate, useSearchParams } from 'react-router-dom'
import rehypeHighlight from 'rehype-highlight'
import ReactMarkdown, { defaultUrlTransform } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { wikilinksToMarkdownLinks } from '../lib/wikilinks'
import { taskRefsToMarkdownLinks } from '../lib/taskrefs'
import { useNoteByTitle } from '../api/hooks'
import { TaskRefLink } from './TaskRefText'

export function MarkdownRenderer({ source }: { source: string }) {
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()

  function openTask(id: number) {
    const next = new URLSearchParams(params)
    next.set('task', String(id))
    setParams(next, { replace: true })
  }

  return (
    <div className="prose prose-sm max-w-none dark:prose-invert">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[rehypeHighlight]}
        urlTransform={(url) =>
          url.startsWith('taskref:') || url.startsWith('wikilink:') ? url : defaultUrlTransform(url)
        }
        components={{
          a: ({ href, children }) => {
            if (href?.startsWith('wikilink:')) {
              const title = decodeURIComponent(href.replace('wikilink:', ''))
              return <WikiLink title={title} onNavigate={(id) => navigate(`/notes/${id}`)}>{children}</WikiLink>
            }
            if (href?.startsWith('taskref:')) {
              const ref = decodeURIComponent(href.replace('taskref:', ''))
              return <TaskRefLink taskRef={ref} onOpen={openTask}>{children}</TaskRefLink>
            }
            return (
              <a href={href} target="_blank" rel="noreferrer">
                {children}
              </a>
            )
          },
        }}
      >
        {wikilinksToMarkdownLinks(taskRefsToMarkdownLinks(source))}
      </ReactMarkdown>
    </div>
  )
}

function WikiLink({
  title,
  onNavigate,
  children,
}: {
  title: string
  onNavigate: (id: number) => void
  children: React.ReactNode
}) {
  const { data: note } = useNoteByTitle(title)
  return (
    <a
      className={note ? 'text-primary underline' : 'text-destructive underline decoration-dotted'}
      href="#"
      onClick={(e) => {
        e.preventDefault()
        if (note) onNavigate(note.id)
      }}
      title={note ? undefined : `"${title}" does not exist yet`}
    >
      {children}
    </a>
  )
}
