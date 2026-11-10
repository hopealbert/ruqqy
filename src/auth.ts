import NextAuth from 'next-auth';
import Google from 'next-auth/providers/google';
import Credentials from 'next-auth/providers/credentials';
import { PrismaAdapter } from '@auth/prisma-adapter';
import bcrypt from 'bcryptjs';
import authConfig from './auth.config';
import { prisma } from '@/lib/prisma';
import { sendCapiEvent } from '@/lib/meta';
import { recordEvent, EVENT } from '@/lib/events';
import { getEnrolledCourseSlugs } from '@/lib/payments';
import { userIsStaff } from '@/lib/permissions';
import { CONSENT_ACCEPTED, CONSENT_COOKIE } from '@/lib/consent';

/** Consent state from the current request's cookies, when available. */
async function requestConsent(): Promise<boolean> {
  try {
    const { cookies } = await import('next/headers');
    const store = await cookies();
    return store.get(CONSENT_COOKIE)?.value === CONSENT_ACCEPTED;
  } catch {
    return false; // no request context — treat as no consent
  }
}

const googleConfigured = !!(process.env.GOOGLE_CLIENT_ID && process.env.GOOGLE_CLIENT_SECRET);
export const googleEnabled = googleConfigured;

export const { handlers, auth, signIn, signOut } = NextAuth({
  ...authConfig,
  adapter: PrismaAdapter(prisma),
  session: { strategy: 'jwt' },
  providers: [
    ...(googleConfigured
      ? [
          Google({
            clientId: process.env.GOOGLE_CLIENT_ID,
            clientSecret: process.env.GOOGLE_CLIENT_SECRET,
          }),
        ]
      : []),
    Credentials({
      name: 'Email or username',
      credentials: {
        identifier: { label: 'Email or username', type: 'text' },
        password: { label: 'Password', type: 'password' },
      },
      authorize: async (credentials) => {
        const identifier = String(credentials?.identifier || '').trim();
        const password = String(credentials?.password || '');
        if (!identifier || !password) return null;
        const user = await prisma.user.findFirst({
          where: { OR: [{ email: identifier.toLowerCase() }, { username: identifier }] },
        });
        if (!user || !user.passwordHash) return null;
        const ok = await bcrypt.compare(password, user.passwordHash);
        if (!ok) return null;
        return { id: user.id, name: user.name, email: user.email };
      },
    }),
  ],
  callbacks: {
    ...authConfig.callbacks,
    // Keep role/access fresh from the DB on Node-runtime requests so admin
    // changes (promote, grant, revoke) take effect without re-login.
    jwt: async ({ token, user }) => {
      const userId = user?.id || (token.uid as string | undefined);
      if (userId) {
        const dbUser = await prisma.user.findUnique({
          where: { id: userId },
          select: { role: true, access: true },
        });
        if (dbUser) {
          token.uid = userId;
          token.role = dbUser.role;
          token.access = dbUser.access;
          // Enrolled course slugs ride in the token so the edge middleware
          // can gate per-course content without a database query.
          token.enrolled = await getEnrolledCourseSlugs(userId);
          // Staff flag (any permission grant) so middleware can open /admin;
          // section-level checks always re-read grants from the DB.
          token.staff = dbUser.role === 'ADMIN' ? true : await userIsStaff(userId);
        }
      }
      return token;
    },
  },
  events: {
    // Fires on first sign-in creating a user — i.e. Google sign-ups.
    createUser: async ({ user }) => {
      if (user.id) await recordEvent(user.id, EVENT.SIGNUP, { provider: 'google' });
      if (user.email) {
        void sendCapiEvent({
          eventName: 'CompleteRegistration',
          email: user.email,
          eventId: crypto.randomUUID(),
          eventSourceUrl: `${process.env.NEXTAUTH_URL || ''}/signup`,
          consent: await requestConsent(),
        });
      }
    },
    signIn: async ({ user, account }) => {
      if (user.id) {
        await recordEvent(user.id, EVENT.SIGNIN, { provider: account?.provider || 'unknown' });
      }
    },
  },
});
