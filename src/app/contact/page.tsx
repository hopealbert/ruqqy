import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import ContactForm from '@/components/ContactForm';
import { apiEnabled } from '@/lib/api/flags';
import { getSitePage } from '@/lib/api/content';
import { supportEmail } from '@/lib/email';

export const dynamic = 'force-dynamic';

export const metadata: Metadata = { title: 'Contact' };

export default async function ContactPage() {
  // Copy comes from the content service (site page "contact"); the form
  // posts to the platform service via /api/contact. There is no old page
  // to roll back to — the flag only gates the copy source.
  const page = apiEnabled('PAGES') ? await getSitePage('contact') : null;
  if (apiEnabled('PAGES') && !page) notFound();
  const email = supportEmail();
  const blocks = page?.blocks ?? [{ heading: 'Email us', body: email ? `You can reach Ruqqi Academy at ${email} — we read every message.` : 'We read every message.' }];

  return (
    <div className="container page">
      <div className="page-head">
        <h1>{page?.title ?? 'Contact'}</h1>
      </div>
      <div className="faq-text">
        {blocks.map((b, i) => (
          <div key={i}>
            {b.heading ? <h2>{b.heading}</h2> : null}
            {b.body ? <p>{b.body}</p> : null}
          </div>
        ))}
      </div>
      <section aria-labelledby="contact-form-heading">
        <h2 id="contact-form-heading">Send us a message</h2>
        <ContactForm />
      </section>
    </div>
  );
}
