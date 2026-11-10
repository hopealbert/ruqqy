import type { Metadata } from 'next';
import { supportEmail } from '@/lib/email';
import { SITE_NAME } from '@/lib/site';

export const metadata: Metadata = { title: 'Privacy policy' };

export default function PrivacyPage() {
  const support = supportEmail();
  return (
    <div className="container narrow prose">
      <h1>Privacy policy</h1>
      <p>
        This policy explains what personal data {SITE_NAME} (the “service”, operated from the
        United Kingdom) holds about you, why, and the choices you have. If anything here is
        unclear, contact us{support ? <> at <a href={`mailto:${support}`}>{support}</a></> : ' using the support email address shown in your account emails'}.
      </p>

      <h2>What we hold and why</h2>
      <ul>
        <li>
          <strong>Account details</strong> — your name, username and email address, so we can
          create and secure your account, sign you in, and send account emails (verification,
          password resets, enrolment confirmations).
        </li>
        <li>
          <strong>Learning progress</strong> — sessions you complete, scores you record and
          milestones you tick off, so your dashboard reflects your progress and we can support
          your learning.
        </li>
        <li>
          <strong>Orders</strong> — enrolment orders and any discount code used. Enrolment is
          currently free; we do not take or store card details. If paid checkout is introduced
          later, payments will be handled by a payment processor and this policy will be updated
          before that happens.
        </li>
        <li>
          <strong>Activity log</strong> — a timestamped record of account events (sign-up,
          sign-ins, progress and checkout events) used to run the service, prevent abuse and —
          in future — power student-support follow-ups.
        </li>
        <li>
          <strong>Authentication data</strong> — if you sign in with Google, we receive your
          name, email address and profile identifier from Google. Passwords for email accounts
          are stored only as a one-way hash.
        </li>
      </ul>

      <h2>Cookies and advertising measurement</h2>
      <p>
        We use a small number of first-party cookies: one to keep you signed in, and one to
        remember your cookie-consent choice. With your consent, we also use the Meta (Facebook)
        Pixel and Meta’s Conversions API to measure how our advertising performs — for example,
        whether an advert led to a sign-up or a completed enrolment. These tools receive hashed
        identifiers (such as a hashed email address) and event details, never your password or
        course content. The pixel does not load, and server-side events are not sent, until you
        accept cookies; you can change your choice at any time via “Cookie settings” in the
        footer.
      </p>

      <h2>Who else processes data</h2>
      <p>
        We use a small set of processors to run the service: a hosting provider and a managed
        database for the application itself, an email provider for transactional messages, and
        (with consent) Meta for advertising measurement. We do not sell personal data.
      </p>

      <h2>How long we keep it</h2>
      <p>
        Account, progress and order data are kept while your account is open. If you ask us to
        delete your account, we will remove your personal data except where we must keep a
        record for legal or accounting reasons.
      </p>

      <h2>Your rights</h2>
      <p>
        Under UK data protection law you can ask for a copy of your data, ask us to correct or
        delete it, object to or restrict its use, and withdraw consent for advertising
        measurement at any time. Contact us{support ? <> at <a href={`mailto:${support}`}>{support}</a></> : ' using the support email address shown in your account emails'} and
        we will respond within one month. You can also complain to the Information
        Commissioner’s Office (ICO) if you believe your data has been mishandled.
      </p>
    </div>
  );
}
