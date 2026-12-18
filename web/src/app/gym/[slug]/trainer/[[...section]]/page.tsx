import TrainerWorkspace from '@/features/trainer/TrainerWorkspace';

export default async function TrainerPage({ params }: { params: Promise<{ slug: string; section?: string[] }> }) {
  const { slug } = await params;
  return <TrainerWorkspace slug={slug} />;
}
