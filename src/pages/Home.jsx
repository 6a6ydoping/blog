import { useEffect, useState } from 'react'
import { motion } from 'framer-motion'
import { Link } from 'react-router-dom'
import TerminalText from '../components/TerminalText'
import GlitchText from '../components/GlitchText'
import PostCard from '../components/PostCard'
import { fetchPosts } from '../lib/api'

const terminalLines = [
  'whoami',
  'Ali Emamian — Senior Golang Developer',
  'location: Almaty, Kazakhstan',
  'employer: KMF Bank',
  'mission: get 1% better every day',
  '',
]

const stats = [
  { label: 'Role',       value: 'Senior Go Dev' },
  { label: 'Company',    value: 'KMF Bank' },
  { label: 'City',       value: 'Almaty' },
  { label: 'Obsessions', value: 'Code · Ball · Books' },
]

export default function Home() {
  const [posts, setPosts]   = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchPosts()
      .then(data => setPosts(data.slice(0, 3)))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  return (
    <main className="max-w-5xl mx-auto px-6 pt-28 pb-16">
      {/* Hero */}
      <section className="min-h-[60vh] flex flex-col justify-center">
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ duration: 0.4 }}
          className="mb-2 text-green-toxic/40 text-sm"
        >
          <span className="text-green-toxic/30">// </span>welcome to my space
        </motion.div>

        <motion.h1
          initial={{ opacity: 0, x: -20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.5, delay: 0.1 }}
          className="text-5xl md:text-7xl font-bold text-green-toxic text-glow mb-2 leading-none"
        >
          <GlitchText>Ali Emamian</GlitchText>
        </motion.h1>

        <motion.p
          initial={{ opacity: 0, x: -20 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ duration: 0.5, delay: 0.2 }}
          className="text-xl md:text-2xl text-green-toxic/60 mb-8 font-light"
        >
          Senior Golang Developer · Almaty
        </motion.p>

        <motion.div
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5, delay: 0.35 }}
          className="bg-black-card border border-green-toxic/20 rounded-sm p-5 max-w-xl mb-10"
        >
          <TerminalText lines={terminalLines} />
        </motion.div>

        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ duration: 0.5, delay: 1.6 }}
          className="flex flex-wrap gap-3"
        >
          <Link
            to="/blog"
            className="px-5 py-2.5 bg-green-toxic text-black font-semibold text-sm hover:bg-green-dim transition-colors rounded-sm shadow-glow"
          >
            read the journal →
          </Link>
          <Link
            to="/about"
            className="px-5 py-2.5 border border-green-toxic/40 text-green-toxic/70 text-sm hover:border-green-toxic hover:text-green-toxic transition-all rounded-sm"
          >
            about me
          </Link>
        </motion.div>
      </section>

      {/* Stats strip */}
      <motion.section
        initial={{ opacity: 0, y: 20 }}
        whileInView={{ opacity: 1, y: 0 }}
        viewport={{ once: true }}
        transition={{ duration: 0.5 }}
        className="grid grid-cols-2 md:grid-cols-4 gap-px border border-green-toxic/15 rounded-sm overflow-hidden my-16"
      >
        {stats.map(({ label, value }) => (
          <div key={label} className="bg-black-card px-5 py-4">
            <div className="text-green-toxic/30 text-xs mb-1">{label}</div>
            <div className="text-green-toxic text-sm font-medium">{value}</div>
          </div>
        ))}
      </motion.section>

      {/* Recent posts */}
      <section>
        <motion.div
          initial={{ opacity: 0 }}
          whileInView={{ opacity: 1 }}
          viewport={{ once: true }}
          className="flex items-center justify-between mb-6"
        >
          <h2 className="text-green-toxic text-lg font-semibold">
            <span className="text-green-toxic/30 mr-2">//</span>recent entries
          </h2>
          <Link to="/blog" className="text-green-toxic/40 text-sm hover:text-green-toxic transition-colors">
            view all →
          </Link>
        </motion.div>

        {loading ? (
          <div className="text-green-toxic/30 text-sm flex items-center gap-2">
            <span className="inline-block w-2 h-4 bg-green-toxic animate-cursor-blink" />
            loading…
          </div>
        ) : posts.length === 0 ? (
          <p className="text-green-toxic/30 text-sm">// no entries yet</p>
        ) : (
          <div className="grid md:grid-cols-3 gap-4">
            {posts.map((post, i) => (
              <PostCard key={post.id} post={post} index={i} />
            ))}
          </div>
        )}
      </section>
    </main>
  )
}
