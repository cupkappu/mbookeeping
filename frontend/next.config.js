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
        source: '/api/transactions/:path*',
        destination: 'http://transaction_service:8080/api/v1/transactions/:path*',
      },
      {
        source: '/api/categories/:path*',
        destination: 'http://category_service:8080/api/v1/categories/:path*',
      },
      {
        source: '/api/category/:path*',
        destination: 'http://category_service:8080/api/v1/categories/:path*',
      },
      {
        source: '/api/reports/:path*',
        destination: 'http://report_service:8080/api/v1/reports/:path*',
      },
      {
        source: '/api/report/:path*',
        destination: 'http://report_service:8080/api/v1/reports/:path*',
      },
    ]
  },
}

module.exports = nextConfig
