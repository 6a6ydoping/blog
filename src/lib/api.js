export const CATEGORIES = {
  progress: { label: 'Progress',        color: '#39FF14' },
  quotes:   { label: 'Quotes',          color: '#00ff99' },
  sport:    { label: 'Sport',           color: '#00ffcc' },
  books:    { label: 'Books & Articles',color: '#66ff33' },
  work:     { label: 'Work',            color: '#ccff33' },
}

async function get(path) {
  const r = await fetch('/api' + path)
  if (!r.ok) throw new Error(`API error ${r.status}`)
  return r.json()
}

export const fetchPosts    = (category) => get('/posts' + (category ? `?category=${category}` : ''))
export const fetchPost     = (slug)     => get(`/posts/${slug}`)
export const fetchQuotes   = ()         => get('/quotes')
export const fetchAbout    = ()         => get('/about').then(d => d.value)
