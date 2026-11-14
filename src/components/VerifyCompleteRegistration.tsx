'use client';
import { useSearchParams } from 'next/navigation';
import { useEffect, useRef } from 'react';
import { fbqTrack } from '@/lib/tracking';

// Fires the browser CompleteRegistration for an email verification.
// The /verify-email BFF redirects to /account?verify=done&eid=<event_id>
// where eid is the deterministic event_id the identity service
// returned for the verification — the SAME event_id the server CAPI
// event carries, so Meta deduplicates the pair (event_name +
// event_id). Fires once, only when both params are present; a
// verification without an eid (legacy path, or a Google sign-in, where
// there is no browser verification) fires nothing.
export default function VerifyCompleteRegistration() {
  const searchParams = useSearchParams();
  const fired = useRef(false);
  useEffect(() => {
    if (fired.current) return;
    const verify = searchParams.get('verify');
    const eid = searchParams.get('eid');
    if (verify !== 'done' || !eid) return;
    fired.current = true;
    fbqTrack('CompleteRegistration', {}, eid);
  }, [searchParams]);
  return null;
}
