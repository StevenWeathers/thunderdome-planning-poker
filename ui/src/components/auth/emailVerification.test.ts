import { describe, expect, it } from 'vitest';

import { EMAIL_NOT_VERIFIED, isEmailNotVerified } from './emailVerification';

const rejection = (status: number, body: string) => [new Error('failed'), new Response(body, { status })];

describe('isEmailNotVerified', () => {
  it('is true for a 403 with the EMAIL_NOT_VERIFIED code', async () => {
    expect(await isEmailNotVerified(rejection(403, JSON.stringify({ error: EMAIL_NOT_VERIFIED })))).toBe(true);
  });

  it.each([
    ['another 403 code', rejection(403, JSON.stringify({ error: 'USER_DISABLED' }))],
    ['the right code with another status', rejection(401, JSON.stringify({ error: EMAIL_NOT_VERIFIED }))],
    ['a 500', rejection(500, JSON.stringify({ error: EMAIL_NOT_VERIFIED }))],
    ['a body that is not JSON', rejection(403, 'nope')],
    ['an empty body', rejection(403, '')],
    ['a body without a code', rejection(403, '{}')],
    ['a rejection without a response', [new Error('network')]],
    ['an error that is not a rejection pair', new Error('network')],
    ['undefined', undefined],
    ['null', null],
  ])('is false for %s', async (_name, error) => {
    expect(await isEmailNotVerified(error)).toBe(false);
  });
});
