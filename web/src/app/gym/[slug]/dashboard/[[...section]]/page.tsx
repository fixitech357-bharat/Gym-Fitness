import GymWorkspace from '@/features/gym/GymWorkspace';

export default async function GymDashboardPage({ params }: { params: Promise<{ slug: string; section?: string[] }> }) {
  const { slug } = await params;
  return <GymWorkspace slug={slug} />;
}
