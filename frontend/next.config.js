/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  async rewrites() {
    return [
      {
        source: '/api/category/:path*',
        destination: 'http://localhost:8081/api/v1/:path*',
      },
      {
        source: '/api/report/:path*',
        destination: 'http://localhost:8082/api/v1/:path*',
      },
    ]
  },
}

module.exports = nextConfig
