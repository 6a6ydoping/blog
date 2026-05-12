import { useEffect, useState } from 'react'
import { useParams, Link, Navigate } from 'react-router-dom'
import { motion } from 'framer-motion'
import { fetchPost, CATEGORIES } from '../lib/api'

function renderMarkdown(text) {
  const lines = text.split('\n')
  const elements = []
  let i = 0

  while (i < lines.length) {
    const line = lines[i]

    if (line.startsWith('**') && line.endsWith('**') && line.length > 4) {
      elements.push(
        <h3 key={i} className="text-green-toxic font-semibold text-sm mt-5 mb-2">
          {line.slice(2, -2)}
        </h3>
      )
    } else if (line.startsWith('- ')) {
      const items = []
      while (i < lines.length && lines[i].startsWith('- ')) {
        items.push(renderInline(lines[i].slice(2)))
        i++
      }
      elements.push(
        <ul key={`ul-${i}`} className="space-y-1 my-2">
          {items.map((item, j) => (
            <li key={j} className="flex gap-2 text-green-toxic/70 text-sm">
              <span className="text-green-toxic mt-0.5 text-xs flex-shrink-0">▸</span>
              <span>{item}</span>
            </li>
          ))}
        </ul>
      )
      continue
    } else if (line.trim() === '') {
      elements.push(<div key={i} className="h-3" />)
    } else {
      elements.push(
        <p key={i} className="text-green-toxic/70 text-sm leading-relaxed">
          {renderInline(line)}
        </p>
      )
    }
    i++
  }

  return elements
}

function renderInline(text) {
  const parts = text.split(/(\*\*[^*]+\*\*|`[^`]+`)/)
  return parts.map((part, i) => {
    if (part.startsWith('**') && part.endsWith('**')) {
      return <strong key={i} className="text-green-toxic font-semibold">{part.slice(2, -2)}</strong>
    }
    if (part.startsWith('`') && part.endsWith('`')) {
      return <code key={i} className="bg-black-border text-green-toxic/90 px-1.5 py-0.5 rounded text-xs font-mono">{part.slice(1, -1)}</code>
    }
    return part
  })
}

export default function Post() {
  const { slug } = useParams()
  const [post, setPost]     = useState(null)
  const [loading, setLoading] = useState(true)
  const [notFound, setNotFound] = useState(false)

  useEffect(() => {
    fetchPost(slug)
      .then(setPost)
      .catch(() => setNotFound(true))
      .finally(() => setLoading(false))
  }, [slug])

  if (loading) {
    return (
      <main className="max-w-2xl mx-auto px-6 pt-28">
        <div className="text-green-toxic/30 text-sm flex items-center gap-2">
          <span className="inline-block w-2 h-4 bg-green-toxic animate-cursor-blink" />
          loading…
        </div>
      </main>
    )
  }

  if (notFound || !post) return <Navigate to="/blog" replace />

  const cat = CATEGORIES[post.category] || { label: post.category, color: '#39FF14' }

  return (
    <main className="max-w-2xl mx-auto px-6 pt-28 pb-16">
      <motion.div
        initial={{ opacity: 0, y: 16 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.4 }}
      >
        <Link
          to="/blog"
          className="text-green-toxic/40 text-xs hover:text-green-toxic transition-colors mb-8 inline-block"
        >
          ← back to journal
        </Link>

        <div className="flex items-center gap-3 mb-4">
          <span
            className="text-xs px-2 py-0.5 border rounded-sm"
            style={{ color: cat.color, borderColor: cat.color + '50' }}
          >
            {cat.label}
          </span>
          <span className="text-green-toxic/30 text-xs">{post.date}</span>
        </div>

        <h1 className="text-3xl md:text-4xl font-bold text-green-toxic text-glow mb-8 leading-tight">
          {post.title}
        </h1>

        <div className="border-t border-green-toxic/10 pt-8 space-y-1">
          {renderMarkdown(post.content)}
        </div>
      </motion.div>
    </main>
  )
}
