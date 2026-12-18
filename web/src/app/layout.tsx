import type { Metadata, Viewport } from 'next';
import './globals.css';
import { ToastProvider } from '@/components/Toast';

export const metadata: Metadata = {
  title: 'JourneyFitDaily — Run your gym. Grow your fitness.',
  description:
    'JourneyFitDaily is the all-in-one fitness platform for gyms, trainers and individuals: memberships, payments, workouts, nutrition, progress tracking and white-label branded websites.',
};

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  themeColor: '#0B1220',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <ToastProvider>{children}</ToastProvider>
      </body>
    </html>
  );
}
