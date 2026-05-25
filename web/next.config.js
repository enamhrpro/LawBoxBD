/** @type {import('next').NextConfig} */
const nextConfig = {
  // Required for the Docker multi-stage build (copies only production files)
  output: 'standalone',

  async rewrites() {
    // INTERNAL_API_URL is used inside Docker (container-to-container).
    // NEXT_PUBLIC_API_URL is the public URL visible to the browser (dev only).
    const apiUrl =
      process.env.INTERNAL_API_URL ||
      process.env.NEXT_PUBLIC_API_URL ||
      'http://localhost:8000';
    return [
      {
        source: '/api/:path*',
        destination: `${apiUrl}/api/:path*`,
      },
    ];
  },
};

module.exports = nextConfig;
