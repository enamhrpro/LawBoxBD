import { NextResponse } from 'next/server';

const SERVICES = [
  { name: 'API Gateway',    url: process.env.INTERNAL_API_URL ?? 'http://api-gateway:8000' },
  { name: 'Auth',           url: 'http://auth-service:8080' },
  { name: 'Chamber',        url: 'http://chamber-service:8081' },
  { name: 'Case',           url: 'http://case-service:8082' },
  { name: 'Billing',        url: 'http://billing-service:8083' },
  { name: 'Document',       url: 'http://document-service:8084' },
  { name: 'AI Assistant',   url: 'http://ai-assistant-service:8085' },
];

export const dynamic = 'force-dynamic';

export async function GET() {
  const results = await Promise.all(
    SERVICES.map(async ({ name, url }) => {
      const t0 = Date.now();
      try {
        const res = await fetch(`${url}/health`, {
          signal: AbortSignal.timeout(3000),
          cache: 'no-store',
        });
        return { name, ok: res.ok, ms: Date.now() - t0 };
      } catch {
        return { name, ok: false, ms: Date.now() - t0 };
      }
    }),
  );
  return NextResponse.json(results);
}
