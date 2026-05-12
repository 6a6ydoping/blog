import { Link } from 'react-router-dom'
import { motion } from 'framer-motion'
import { CATEGORIES } from '../lib/api'

export default function PostCard({ post, index = 0 }) {
  const cat = CATEGORIES[post.category] || { label: post.category, color: '#39FF14' }

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, delay: index * 0.08 }}
      whileHover={{ scale: 1.01, transition: { duration: 0.15 } }}
    >
      <Link
        to={`/blog/${post.slug}`}
        className="block bg-black-card border border-green-toxic/20 hover:border-green-toxic/60 rounded-sm p-5 transition-all duration-200 hover:border-glow group"
      >
        <div className="flex items-center justify-between mb-3">
          <span
            className="text-xs px-2 py-0.5 border rounded-sm font-medium"
            style={{ color: cat.color, borderColor: cat.color + '50' }}
          >
            {cat.label}
          </span>
          <span className="text-green-toxic/30 text-xs">{post.date}</span>
        </div>
        <h3 className="text-green-toxic text-base font-semibold mb-2 group-hover:text-glow-sm transition-all">
          {post.title}
        </h3>
        <p className="text-green-toxic/50 text-sm leading-relaxed line-clamp-2">{post.excerpt}</p>
        <div className="mt-3 text-green-toxic/30 text-xs group-hover:text-green-toxic/60 transition-colors">
          read more →
        </div>
      </Link>
    </motion.div>
  )
}
