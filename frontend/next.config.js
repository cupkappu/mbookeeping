/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  output: 'standalone',
  async rewrites() {
    return [
      {
        source: '/api/auth/:path*',
        destination: 'http://identity_service:8080/api/v1/auth/:path*',
      },
      {
        source: '/api/category/:path*',
        destination: 'http://category_service:8080/api/v1/:path*',
      },
      {
        source: '/api/report/:path*',
        destination: 'http://report_service:8080/api/v1/:path*',
      },
    ]
  },
}

module.exports = nextConfig
