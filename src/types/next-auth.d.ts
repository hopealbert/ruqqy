import type { DefaultSession } from 'next-auth';

declare module 'next-auth' {
  interface Session {
    user: {
      id: string;
      role: 'USER' | 'ADMIN';
      access: boolean;
      /** Slugs of the modules opened by the user's programme enrolments. */
      enrolled?: string[];
      /** True when the user holds at least one staff permission grant. */
      staff?: boolean;
    } & DefaultSession['user'];
  }
}

declare module 'next-auth/jwt' {
  interface JWT {
    uid?: string;
    role?: 'USER' | 'ADMIN';
    access?: boolean;
    enrolled?: string[];
    staff?: boolean;
  }
}
