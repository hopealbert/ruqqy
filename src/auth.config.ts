import type { NextAuthConfig } from 'next-auth';

// Edge-safe configuration used by middleware. Providers, the Prisma adapter
// and DB-backed callbacks live in src/auth.ts (Node runtime).
export default {
  trustHost: true,
  pages: { signIn: '/signin' },
  providers: [],
  callbacks: {
    authorized: ({ auth, request }) => {
      const { pathname } = request.nextUrl;
      const user = auth?.user;
      // /admin: super admins, or staff holding at least one permission grant
      // (the flag rides in the token; sections re-check grants server-side).
      if (pathname.startsWith('/admin')) return !!user && (user.role === 'ADMIN' || user.staff === true);
      const member = ['/dashboard', '/account', '/checkout'].some((p) => pathname.startsWith(p));
      if (member) return !!user;
      // Module content: /courses/<slug>/… requires enrolment in the
      // programme that module belongs to. The token carries the slugs of
      // every module opened by the user's programme enrolments (modules are
      // never gated individually). Module overview pages stay reachable so a
      // signed-in non-enrolled user sees the enrol call-to-action; deeper
      // content redirects there instead of bouncing to the sign-in page.
      const courseMatch = pathname.match(/^\/courses\/([^/]+)(\/.*)?$/);
      if (courseMatch) {
        if (!user) return false;
        const [, slug, rest] = courseMatch;
        const override = user.role === 'ADMIN' || user.access === true;
        const enrolled = override || (user.enrolled || []).includes(slug);
        if (enrolled) return true;
        if (!rest) return true; // overview page renders the CTA itself
        return Response.redirect(new URL(`/courses/${slug}`, request.url));
      }
      // /programme is intentionally NOT gated here: /programme/<slug> is the
      // public programme sales page (plus public lesson previews). The
      // member-only programme documents served by the same route gate
      // themselves server-side in the page.
      const content = ['/calendar'].some((p) => pathname.startsWith(p));
      if (content) {
        if (!user) return false;
        // Programme-level areas: override or enrolment in any programme.
        return user.role === 'ADMIN' || user.access === true || (user.enrolled || []).length > 0;
      }
      return true;
    },
    jwt: ({ token }) => token,
    session: ({ session, token }) => ({
      ...session,
      user: {
        ...session.user,
        id: (token.uid as string) || session.user.id,
        role: token.role as 'USER' | 'ADMIN',
        access: token.access as boolean,
        enrolled: (token.enrolled as string[] | undefined) || [],
        staff: token.staff === true,
      },
    }),
  },
} satisfies NextAuthConfig;
