import NextAuth from 'next-auth';
import authConfig from '@/auth.config';

export const { auth: middleware } = NextAuth(authConfig);
export default middleware;

export const config = {
  matcher: ['/dashboard/:path*', '/account/:path*', '/checkout/:path*', '/courses/:path*', '/calendar/:path*', '/programme/:path*', '/admin/:path*'],
};
