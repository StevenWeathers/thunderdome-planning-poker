// No 0/O or 1/I/L, so codes survive being read aloud or retyped. A single letter case for the same reason.
export const CODE_ALPHABET = 'ABCDEFGHJKMNPQRSTUVWXYZ23456789';
// 31^8 is roughly 40 bits of entropy, while staying short enough to type
export const CODE_LENGTH = 8;

export function generateCode(): string {
  // bytes at or above this would favor the start of the alphabet, so they are redrawn
  const limit = 256 - (256 % CODE_ALPHABET.length);
  const byte = new Uint8Array(1);
  let code = '';

  while (code.length < CODE_LENGTH) {
    // unlike crypto.randomUUID, getRandomValues also works for self-hosted instances served over plain HTTP
    crypto.getRandomValues(byte);
    if (byte[0] < limit) {
      code += CODE_ALPHABET[byte[0] % CODE_ALPHABET.length];
    }
  }

  return code;
}
