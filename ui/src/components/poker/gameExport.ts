/** a name safe to use as a file name */
export const exportFileName = (gameName: string, extension: string) => {
  const base = gameName
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, '-')
    .replace(/^-+|-+$/g, '');

  return `${base || 'game'}-results.${extension}`;
};

export function downloadText(fileName: string, text: string, type: string) {
  // the byte order mark has spreadsheets read the text as UTF-8
  const blob = new Blob([type === 'text/csv' ? '﻿' : '', text], { type: `${type};charset=utf-8` });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
