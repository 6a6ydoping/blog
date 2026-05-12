import { useState } from 'react'

export default function GlitchText({ children, className = '' }) {
  const [glitching, setGlitching] = useState(false)

  const trigger = () => {
    setGlitching(true)
    setTimeout(() => setGlitching(false), 300)
  }

  return (
    <span
      className={`relative inline-block cursor-default select-none ${glitching ? 'animate-glitch' : ''} ${className}`}
      onMouseEnter={trigger}
      data-text={children}
    >
      {children}
      {glitching && (
        <>
          <span
            className="absolute top-0 left-0 text-cyan-400 opacity-70"
            style={{ clipPath: 'polygon(0 30%, 100% 30%, 100% 50%, 0 50%)', transform: 'translateX(-2px)' }}
            aria-hidden
          >
            {children}
          </span>
          <span
            className="absolute top-0 left-0 text-red-500 opacity-70"
            style={{ clipPath: 'polygon(0 60%, 100% 60%, 100% 75%, 0 75%)', transform: 'translateX(2px)' }}
            aria-hidden
          >
            {children}
          </span>
        </>
      )}
    </span>
  )
}
