/** @type {import('next').NextConfig} */
const nextConfig = {
  env: {
    FANDOM_SERVICE_URL: process.env.FANDOM_BASE_URL || 'http://localhost:3000',
    USER_SERVICE_URL:   process.env.USER_BASE_URL   || 'http://localhost:3000',
  },
}

module.exports = nextConfig
