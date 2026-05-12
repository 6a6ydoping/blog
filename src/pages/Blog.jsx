import { useState, useEffect } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import PostCard from '../components/PostCard'
import { fetchPosts, CATEGORIES } from '../lib/api'

const allCats = [
  { id: 'all', label: 'All' },
  ...Object.entries(CATEGORIES).map(([id, c]) => ({ id, label: c.label })),
]

export default function Blog() {
  const [active, setActive]   = useState('all')
  const [posts, setPosts]     = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError]     = useState(null)

  useEffect(() => {
    setLoading(true)
    fetchPosts(active === 'all' ? '' : active)
      .then(setPosts)
      .catch(e => setError(e.message))
      .finally(() => setLoading(false))
  }, [active])

  return (
    <main className="max-w-5xl mx-auto px-6 pt-28 pb-16">
      <motion.div
        initial={{ opacity: 0, y: -10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.4 }}
      >
        <div className="text-green-toxic/30 text-sm mb-2">// journal</div>
        <h1 className="text-4xl font-bold text-green-toxic text-glow mb-2">Progress Log</h1>
        <p className="text-green-toxic/40 text-sm mb-8">
          Documenting the grind — code, sport, books, and everything in between.
        </p>
      </motion.div>

      {/* Category filter */}
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.4, delay: 0.15 }}
        className="flex flex-wrap gap-2 mb-8"
      >
        {allCats.map(cat => (
          <button
            key={cat.id}
            onClick={() => setActive(cat.id)}
            className={`px-3 py-1 text-xs border rounded-sm transition-all duration-200 ${
              active === cat.id
                ? 'bg-green-toxic text-black border-green-toxic font-semibold shadow-glow-sm'
                : 'border-green-toxic/20 text-green-toxic/50 hover:border-green-toxic/50 hover:text-green-toxic/80'
            }`}
          >
            {cat.label}
          </button>
        ))}
      </motion.div>

      {loading ? (
        <div className="text-green-toxic/30 text-sm flex items-center gap-2 py-8">
          <span className="inline-block w-2 h-4 bg-green-toxic animate-cursor-blink" />
          loading…
        </div>
      ) : error ? (
        <p className="text-green-toxic/30 text-sm py-8">// error loading posts</p>
      ) : (
        <AnimatePresence mode="wait">
          <motion.div
            key={active}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="grid md:grid-cols-2 lg:grid-cols-3 gap-4"
          >
            {posts.map((post, i) => (
              <PostCard key={post.id} post={post} index={i} />
            ))}
          </motion.div>
        </AnimatePresence>
      )}

      {!loading && !error && posts.length === 0 && (
        <p className="text-green-toxic/30 text-sm text-center py-16">// no entries yet</p>
      )}
    </main>
  )
}
