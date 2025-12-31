import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'GethukSec - Cybersecurity Training Platform',
  description: 'Platform training cybersecurity online dengan model gamifikasi',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="id">
      <body>{children}</body>
    </html>
  )
}

