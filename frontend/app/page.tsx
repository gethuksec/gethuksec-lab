import Link from 'next/link'
import { Button } from '@/components/ui/button'

export default function Home() {
  return (
    <main className="min-h-screen relative flex items-center justify-center px-4">
      <div className="bg-gradient-mesh" />
      <div className="grid-overlay" />
      
      <div className="text-center max-w-2xl relative z-10">
        <h1 className="text-5xl md:text-6xl font-display font-bold mb-6">
          <span className="gradient-text">GethukSec</span> Training Platform
        </h1>
        <p className="text-xl text-text-secondary mb-8">
          Master OWASP Security through hands-on challenges and gamified learning
        </p>
        <div className="flex gap-4 justify-center">
          <Link href="/register">
            <Button size="lg">Get Started</Button>
          </Link>
          <Link href="/login">
            <Button variant="secondary" size="lg">Login</Button>
          </Link>
        </div>
      </div>
    </main>
  )
}

