const units = ['B', 'KB', 'MB', 'GB', 'TB'];

/** a size in bytes as people read it, such as "1.5 MB" */
export function formatFileSize(bytes: number, locale = 'en'): string {
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }

  return `${new Intl.NumberFormat(locale, { maximumFractionDigits: unit === 0 ? 0 : 1 }).format(value)} ${units[unit]}`;
}

/** the extensions the server accepts, which it checks the content of as well */
export const attachmentExtensions = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'txt', 'md', 'json', 'pdf', 'doc', 'docx'];

/** the types as told to people, one for each kind of file */
export const attachmentTypeNames = 'PNG, JPG, GIF, WebP, TXT, MD, JSON, PDF, DOC, DOCX';

export function hasAttachmentExtension(name: string): boolean {
  const dot = name.lastIndexOf('.');

  return dot >= 0 && attachmentExtensions.includes(name.slice(dot + 1).toLowerCase());
}
