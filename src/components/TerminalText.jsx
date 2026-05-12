import { useState, useEffect } from 'react'

export default function TerminalText({ lines, className = '' }) {
  const [displayed, setDisplayed] = useState([])
  const [currentLine, setCurrentLine] = useState(0)
  const [currentChar, setCurrentChar] = useState(0)
  const [done, setDone] = useState(false)

  useEffect(() => {
    if (currentLine >= lines.length) {
      setDone(true)
      return
    }

    const line = lines[currentLine]

    if (currentChar < line.length) {
      const timeout = setTimeout(() => {
        setCurrentChar(c => c + 1)
      }, 28)
      return () => clearTimeout(timeout)
    } else {
      const timeout = setTimeout(() => {
        setDisplayed(prev => [...prev, line])
        setCurrentLine(l => l + 1)
        setCurrentChar(0)
      }, 180)
      return () => clearTimeout(timeout)
    }
  }, [currentLine, currentChar, lines])

  return (
    <div className={`font-mono ${className}`}>
      {displayed.map((line, i) => (
        <div key={i} className="text-green-toxic/80 leading-relaxed">
          <span className="text-green-toxic/40 mr-2">$</span>
          {line}
        </div>
      ))}
      {!done && currentLine < lines.length && (
        <div className="text-green-toxic leading-relaxed">
          <span className="text-green-toxic/40 mr-2">$</span>
          {lines[currentLine].slice(0, currentChar)}
          <span className="inline-block w-2 h-4 bg-green-toxic animate-cursor-blink ml-0.5 align-middle" />
        </div>
      )}
    </div>
  )
}
