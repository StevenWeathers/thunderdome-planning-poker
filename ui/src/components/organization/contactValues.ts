// The server's rules (thunderdome/organizationcontact.go), checked here to point at the field that is wrong.
// thunderdome/testdata/contact_values.json holds the cases both must pass.
import type { ContactFieldType } from '../../types/team';

const phonePattern = /^(\+ ?)?(\([0-9]|\(|[0-9])([0-9 ()./-]*[0-9])?( ?(x|ext\.?|#) ?[0-9]{1,8})?$/;
const phoneBracketPattern = /^[^()]*(\([^()]*[0-9][^()]*\)[^()]*)*$/;
const emailLocalPattern = /^[\p{L}\p{M}\p{N}!#$%&'*+/=?^_`{|}~-]+(\.[\p{L}\p{M}\p{N}!#$%&'*+/=?^_`{|}~-]+)*$/u;
const hostLabelPattern = /^[\p{L}\p{N}]([\p{L}\p{M}\p{N}-]{0,61}[\p{L}\p{M}\p{N}])?$/u;
const topLevelPattern = /^(\p{L}[\p{L}\p{M}]+|xn--[a-zA-Z0-9-]{2,})$/u;
// control characters, and ones that reorder the text around them
const unsafePattern = /[\p{Cc}\u061C\u2028-\u202E\u2066-\u2069]/u;

/** writes digits of any script in ASCII, they are encoded in runs of ten starting at zero */
function asciiDigit(digit: string) {
  const code = digit.codePointAt(0)!;
  let start = code;
  while (/\p{Nd}/u.test(String.fromCodePoint(start - 1))) start--;
  return String((code - start) % 10);
}

/** tidies a value as the server stores it */
export function normalizeContactValue(type: ContactFieldType, value: string) {
  const trimmed = value.trim();
  if (type === 'phone') {
    return trimmed
      .replace(/\p{Bidi_Control}/gu, '')
      .replace(/\p{Nd}/gu, asciiDigit)
      .replace(/\s/g, ' ')
      .replace(/[\p{Dash}\u2212]/gu, '-')
      .replace(/[\uFF01-\uFF5E]/g, c => String.fromCharCode(c.charCodeAt(0) - 0xfee0))
      .trim();
  }
  if (type === 'link' && trimmed) {
    // a port, not a scheme, follows the colon of "example.com:8080"
    const hasScheme = /^[a-z][a-z0-9+.-]*:/i.test(trimmed) && !/^[^/:]+\.[^/:]+:[0-9]+(\/|$)/.test(trimmed);
    if (!hasScheme) return `https://${trimmed}`;
  }
  return trimmed;
}

function validHost(host: string) {
  const labels = host.split('.');
  return (
    labels.length >= 2 &&
    host.length <= 253 &&
    labels.every(label => hostLabelPattern.test(label)) &&
    topLevelPattern.test(labels[labels.length - 1])
  );
}

function validPhone(value: string) {
  if (!phonePattern.test(value) || !phoneBracketPattern.test(value)) return false;
  const number = value.replace(/(x|ext\.?|#) ?[0-9]+$/, '');
  const digits = number.replace(/[^0-9]/g, '');
  if (number.startsWith('+')) return digits.length >= 7 && digits.length <= 15 && digits[0] !== '0';
  return digits.length >= 3 && digits.length <= 17;
}

function validEmail(value: string) {
  const at = value.indexOf('@');
  const bytes = (text: string) => new TextEncoder().encode(text).length;
  const local = value.slice(0, at);
  return (
    at > 0 &&
    bytes(value) <= 254 &&
    bytes(local) <= 64 &&
    emailLocalPattern.test(local) &&
    validHost(value.slice(at + 1))
  );
}

function validLink(value: string) {
  // the address as written, URL() would repair what the server refuses
  const match = /^https?:\/\/(\[[0-9a-f:.]+\]|[^/?#:@\s]+)(:[0-9]+)?([/?#]\S*)?$/i.exec(value);
  if (!match) return false;
  const [, host, port] = match;
  if (port && (Number(port.slice(1)) < 1 || Number(port.slice(1)) > 65535)) return false;
  return host.startsWith('[') || /^(\d{1,3}\.){3}\d{1,3}$/.test(host) || validHost(host);
}

/** whether the normalized value suits a field of the type, an empty one always does */
export function validContactValue(type: ContactFieldType, value: string) {
  if (!value) return true;
  if ([...value].length > 256 || unsafePattern.test(value)) return false;
  if (type === 'email') return validEmail(value);
  if (type === 'phone') return validPhone(value);
  if (type === 'link') return validLink(value);
  return true;
}
