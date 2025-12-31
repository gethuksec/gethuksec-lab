import type { Config } from 'tailwindcss'

const config: Config = {
  content: [
    './pages/**/*.{js,ts,jsx,tsx,mdx}',
    './components/**/*.{js,ts,jsx,tsx,mdx}',
    './app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      colors: {
        primary: {
          blue: '#0066FF',
          'blue-dark': '#0052CC',
          'blue-light': '#3385FF',
        },
        accent: {
          cyan: '#00D4FF',
          purple: '#6B5FFF',
        },
        bg: {
          primary: '#0A0E1A',
          secondary: '#111827',
          tertiary: '#1F2937',
        },
        text: {
          primary: '#F9FAFB',
          secondary: '#D1D5DB',
          muted: '#9CA3AF',
        },
      },
      fontFamily: {
        sans: ['Inter', 'sans-serif'],
        display: ['Space Grotesk', 'sans-serif'],
      },
      backgroundImage: {
        'gradient-primary': 'linear-gradient(135deg, #0066FF, #00D4FF)',
        'gradient-secondary': 'linear-gradient(135deg, #6B5FFF, #0066FF)',
        'gradient-mesh': 'radial-gradient(circle at 20% 50%, rgba(0, 102, 255, 0.15) 0%, transparent 50%), radial-gradient(circle at 80% 80%, rgba(0, 212, 255, 0.1) 0%, transparent 50%), radial-gradient(circle at 40% 20%, rgba(107, 95, 255, 0.1) 0%, transparent 50%)',
      },
      boxShadow: {
        'glow': '0 0 30px rgba(0, 102, 255, 0.3)',
        'glow-sm': '0 0 15px rgba(0, 102, 255, 0.2)',
      },
    },
  },
  plugins: [],
}
export default config

