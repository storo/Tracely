import ProjectDetailClient from './project-detail-client'

// Required for static export with dynamic routes
// Return a placeholder - actual routing is handled client-side
export function generateStaticParams() {
  return [{ id: 'placeholder' }]
}

export default function ProjectPage() {
  return <ProjectDetailClient />
}
