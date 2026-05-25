import { redirect } from 'next/navigation';

export default function Home() {
  // Middleware handles auth check; redirect to app.
  redirect('/dashboard');
}
