import { useEffect, useState } from 'react'
import { motion } from 'framer-motion'
import GlitchText from '../components/GlitchText'
import { fetchAbout } from '../lib/api'

const interests = [
  { icon: '⛹', label: 'Basketball', desc: 'Court is my reset button.' },
  { icon: '⌨', label: 'Coding', desc: 'Go is my language of choice. Clean systems, clean code.' },
  { icon: '📖', label: 'Reading', desc: 'Books, articles, anything that sharpens the mind.' },
  { icon: '🎵', label: 'Music', desc: 'Always on in the background. Helps me get into flow.' },
  { icon: '❝', label: 'Quotes', desc: 'A good quote can reframe your whole day.' },
]

const values = [
  'Ship working software over perfect software.',
  "Show up every day, even when you don't feel like it.",
  'Progress compounds. 1% better daily = 37x in a year.',
  'Keep it simple. In code and in life.',
  'Learn in public. Share what you know.',
]

function FadeIn({ children, delay = 0 }) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 16 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true }}
      transition={{ duration: 0.5, delay }}
    >
      {children}
    </motion.div>
  )
}

export default function About() {
  const [bio, setBio]       = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchAbout()
      .then(setBio)
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  const paragraphs = bio ? bio.split(/\n\n+/) : []

  return (
    <main className="max-w-3xl mx-auto px-6 pt-28 pb-16">
      <FadeIn>
        <div className="text-green-toxic/30 text-sm mb-2">// about.me</div>
        <h1 className="text-4xl md:text-5xl font-bold text-green-toxic text-glow mb-8">
          <GlitchText>Ali Emamian</GlitchText>
        </h1>
      </FadeIn>

      <FadeIn delay={0.1}>
        <div className="bg-black-card border border-green-toxic/20 rounded-sm p-6 mb-10 leading-relaxed text-green-toxic/70 text-sm space-y-3">
          {loading ? (
            <div className="flex items-center gap-2 text-green-toxic/30">
              <span className="inline-block w-2 h-4 bg-green-toxic animate-cursor-blink" />
              loading…
            </div>
          ) : paragraphs.length > 0 ? (
            paragraphs.map((p, i) => <p key={i}>{p}</p>)
          ) : (
            <p className="text-green-toxic/30">// no description yet</p>
          )}
        </div>
      </FadeIn>

      <FadeIn delay={0.2}>
        <h2 className="text-green-toxic text-base font-semibold mb-4">
          <span className="text-green-toxic/30 mr-2">//</span>interests
        </h2>
        <div className="grid sm:grid-cols-2 gap-3 mb-10">
          {interests.map(({ icon, label, desc }) => (
            <motion.div
              key={label}
              whileHover={{ borderColor: 'rgba(57,255,20,0.5)', transition: { duration: 0.15 } }}
              className="bg-black-card border border-green-toxic/15 rounded-sm p-4 flex gap-3 items-start"
            >
              <span className="text-xl mt-0.5">{icon}</span>
              <div>
                <div className="text-green-toxic text-sm font-medium mb-0.5">{label}</div>
                <div className="text-green-toxic/40 text-xs">{desc}</div>
              </div>
            </motion.div>
          ))}
        </div>
      </FadeIn>

      <FadeIn delay={0.3}>
        <h2 className="text-green-toxic text-base font-semibold mb-4">
          <span className="text-green-toxic/30 mr-2">//</span>principles
        </h2>
        <div className="space-y-2">
          {values.map((v, i) => (
            <motion.div
              key={i}
              initial={{ opacity: 0, x: -10 }}
              whileInView={{ opacity: 1, x: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.3, delay: i * 0.07 }}
              className="flex gap-3 items-start text-sm text-green-toxic/60"
            >
              <span className="text-green-toxic mt-0.5 text-xs">▸</span>
              {v}
            </motion.div>
          ))}
        </div>
      </FadeIn>

      <FadeIn delay={0.5}>
        <div className="mt-12 p-5 border border-green-toxic/20 rounded-sm bg-black-card">
          <div className="text-green-toxic/30 text-xs mb-2">// contact</div>
          <p className="text-green-toxic/60 text-sm">
            Based in Almaty. Reach me via{' '}
            <a
              href="mailto:melmgodsobored@gmail.com"
              className="text-green-toxic hover:text-glow transition-all underline underline-offset-4"
            >
              email
            </a>
            {' '}or find me on{' '}
            <a
              href="https://github.com/"
              target="_blank"
              rel="noopener noreferrer"
              className="text-green-toxic hover:text-glow transition-all underline underline-offset-4"
            >
              GitHub
            </a>
            .
          </p>
        </div>
      </FadeIn>
    </main>
  )
}
