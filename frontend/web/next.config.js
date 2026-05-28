/** @type {import('next').NextConfig} */
const nextConfig = {
  reactCompiler: true,
  experimental: {
    // Turbopack opt-in for Next 16; leave off if unstable in CI
    turbo: true,
  },
};

module.exports = nextConfig;