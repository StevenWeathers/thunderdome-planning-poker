/** Whether the browser can create and use passkeys, which needs the JSON helpers of WebAuthn Level 3 */
export function passkeysSupported(): boolean {
  const credential = (globalThis as any).PublicKeyCredential;

  return (
    !!credential &&
    typeof credential.parseCreationOptionsFromJSON === 'function' &&
    typeof credential.parseRequestOptionsFromJSON === 'function' &&
    !!navigator.credentials
  );
}

/** Asks the authenticator to create a passkey from the options the server sent, returning the JSON to send back */
export async function createPasskey(options: any): Promise<any> {
  const publicKey = (globalThis as any).PublicKeyCredential.parseCreationOptionsFromJSON(options.publicKey);
  const credential = (await navigator.credentials.create({ publicKey })) as PublicKeyCredential | null;
  if (!credential) {
    throw new DOMException('No passkey was created', 'NotAllowedError');
  }

  return (credential as any).toJSON();
}

/** Asks the authenticator to sign the server's challenge with a passkey, returning the JSON to send back */
export async function getPasskey(options: any): Promise<any> {
  const publicKey = (globalThis as any).PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey);
  const credential = (await navigator.credentials.get({ publicKey })) as PublicKeyCredential | null;
  if (!credential) {
    throw new DOMException('No passkey was chosen', 'NotAllowedError');
  }

  return (credential as any).toJSON();
}

/** Whether the person dismissed the browser's passkey prompt, which isn't worth an error message */
export function passkeyPromptDismissed(error: unknown): boolean {
  return error instanceof DOMException && error.name === 'NotAllowedError';
}
