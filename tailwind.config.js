/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,jsx}'],
  theme: {
    extend: {
      colors: {
        green: {
          toxic: '#39FF14',
          dim: '#1aff00',
          glow: '#00ff41',
          dark: '#0d2b0d',
        },
        black: {
          DEFAULT: '#000000',
          deep: '#020202',
          card: '#0a0a0a',
          border: '#111111',
        },
      },
      fontFamily: {
        mono: ['"JetBrains Mono"', '"Fira Code"', 'Consolas', 'monospace'],
      },
      boxShadow: {
        glow: '0 0 10px #39FF14, 0 0 20px #39FF1430',
        'glow-lg': '0 0 20px #39FF14, 0 0 40px #39FF1440',
        'glow-sm': '0 0 6px #39FF1460',
      },
      animation: {
        'cursor-blink': 'blink 1s step-end infinite',
        scanline: 'scanline 4s linear infinite',
        glitch: 'glitch 0.3s ease-in-out',
        'fade-in-up': 'fadeInUp 0.6s ease forwards',
      },
      keyframes: {
        blink: {
          '0%, 100%': { opacity: 1 },
          '50%': { opacity: 0 },
        },
        scanline: {
          '0%': { transform: 'translateY(-100%)' },
          '100%': { transform: 'translateY(100vh)' },
        },
        glitch: {
          '0%': { transform: 'translate(0)' },
          '20%': { transform: 'translate(-3px, 2px)' },
          '40%': { transform: 'translate(3px, -2px)' },
          '60%': { transform: 'translate(-1px, 1px)' },
          '80%': { transform: 'translate(1px, -1px)' },
          '100%': { transform: 'translate(0)' },
        },
        fadeInUp: {
          '0%': { opacity: 0, transform: 'translateY(20px)' },
          '100%': { opacity: 1, transform: 'translateY(0)' },
        },
      },
    },
  },
  plugins: [],
}
