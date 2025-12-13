import GraphDetailClient from './graph-detail-client'

// Required for static export with dynamic routes
export function generateStaticParams() {
  return [{ id: 'placeholder' }]
}

export default function GraphDetailPage() {
  return <GraphDetailClient />
}
