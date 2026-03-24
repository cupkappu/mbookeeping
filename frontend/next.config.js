/** @type {import('next').NextConfig} */
const isDev = process.env.NODE_ENV !== 'production';
const serviceUrl = (envKey, localUrl, dockerUrl) => process.env[envKey] || (isDev ? localUrl : dockerUrl);

const nextConfig = {
  reactStrictMode: true,
  eslint: {
    ignoreDuringBuilds: true,
  },
  // output: 'standalone', // 禁用，保留完整环境变量支持
  async rewrites() {
    const authService = serviceUrl('AUTH_SERVICE_URL', 'http://127.0.0.1:8082', 'http://identity_service:8082');
    const transactionService = serviceUrl('TRANSACTION_SERVICE_URL', 'http://127.0.0.1:8086', 'http://transaction_service:8086');
    const categoryService = serviceUrl('CATEGORY_SERVICE_URL', 'http://127.0.0.1:8084', 'http://category_service:8080');
    const reportService = serviceUrl('REPORT_SERVICE_URL', 'http://127.0.0.1:8085', 'http://report_service:8086');
    const journalService = serviceUrl('JOURNAL_SERVICE_URL', 'http://127.0.0.1:8081', 'http://journal_service:8081');
    const rateService = serviceUrl('RATE_SERVICE_URL', 'http://127.0.0.1:8080', 'http://rate_service:8080');

    return [
      {
        source: '/api/auth/:path*',
        destination: `${authService}/api/v1/auth/:path*`,
      },
      {
        source: '/api/transactions/:path*',
        destination: `${transactionService}/api/v1/transactions/:path*`,
      },
      {
        source: '/api/categories/:path*',
        destination: `${categoryService}/api/v1/categories/:path*`,
      },
      {
        source: '/api/category/:path*',
        destination: `${categoryService}/api/v1/categories/:path*`,
      },
      {
        source: '/api/reports/:path*',
        destination: `${reportService}/api/v1/reports/:path*`,
      },
      {
        source: '/api/journal/graphql',
        destination: `${journalService}/graphql`,
      },
      {
        source: '/api/report/:path*',
        destination: `${reportService}/api/v1/reports/:path*`,
      },
      {
        source: '/api/rates/:path*',
        destination: `${rateService}/v1/:path*`,
      },
    ]
  },
}

module.exports = nextConfig
