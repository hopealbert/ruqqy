import type { Metadata } from 'next';
import { supportEmail } from '@/lib/email';
import { SITE_NAME } from '@/lib/site';

export const metadata: Metadata = { title: 'Terms of use' };

export default function TermsPage() {
  const support = supportEmail();
  return (
    <div className="container narrow prose">
      <h1>Terms of use</h1>
      <p>
        These terms govern your use of {SITE_NAME} (the “service”), an online learning
        programme operated from the United Kingdom. By creating an account or enrolling, you
        agree to them. Questions: contact us{support ? <> at <a href={`mailto:${support}`}>{support}</a></> : ' using the support email address shown in your account emails'}.
      </p>

      <h2>Accounts</h2>
      <ul>
        <li>You are responsible for keeping your sign-in details confidential and for activity under your account.</li>
        <li>One account per person. Do not share accounts or course access with others.</li>
        <li>Tell us promptly if you believe your account has been compromised.</li>
      </ul>

      <h2>Enrolment and payment</h2>
      <ul>
        <li>Enrolment is currently free of charge. The price shown at checkout is the price that applies; a valid discount code reduces it as described at checkout.</li>
        <li>If paid enrolment is introduced in future, the price and any refund terms will be shown clearly before you pay, and payments will be handled by a payment processor — we will not store your card details.</li>
        <li>We may withdraw or change course content over time as material is updated; enrolled learners keep access to the catalogue as published from time to time.</li>
      </ul>

      <h2>Course content</h2>
      <ul>
        <li>Course text, code examples and videos linked from the service are provided for your personal learning. Videos remain the property of their respective creators and are linked or embedded under their own terms.</li>
        <li>Code examples are provided “as is” for education; test before using anything in production.</li>
        <li>Do not copy, resell or redistribute substantial parts of the course content.</li>
      </ul>

      <h2>Acceptable use</h2>
      <ul>
        <li>Do not attempt to access other people’s accounts or data, scrape the service at scale, or interfere with its operation.</li>
        <li>We may suspend or close accounts that breach these terms; we will explain why where we reasonably can.</li>
      </ul>

      <h2>Liability</h2>
      <p>
        The service is provided with reasonable care, but we cannot guarantee uninterrupted
        availability. Nothing in these terms limits liability that cannot legally be limited,
        including for death or personal injury caused by negligence or for fraud. Otherwise,
        our liability is limited to the amount you have paid for the service in the preceding
        12 months (currently £0 while enrolment is free).
      </p>

      <h2>Changes and law</h2>
      <p>
        We may update these terms; material changes will be announced on this page before they
        take effect. These terms are governed by the law of England and Wales.
      </p>
    </div>
  );
}
