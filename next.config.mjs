/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // Standalone output: a self-contained server bundle for Docker/Coolify
  // deployments. Vercel ignores this and builds as before.
  output: 'standalone',
};

export default nextConfig;
