/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  async rewrites() {
    const api = process.env.API_ORIGIN || 'http://127.0.0.1:8090';
    return [
      { source: '/api/backend/:path*', destination: `${api}/api/:path*` },
    ];
  },
  eslint: { ignoreDuringBuilds: true },
};

export default nextConfig;
