// An image's caption is its title, which HTML, Markdown and the sanitizer all hold as it is. This puts it under the
// image wherever one is shown.
export function frameImage(image: HTMLImageElement): HTMLElement {
  const frame = document.createElement('span');
  frame.className = 'image-figure';
  const width = image.getAttribute('width') ?? '';
  // a share of the line is the frame's to take, the image fills it
  if (width.endsWith('%')) {
    frame.style.width = width;
    image.style.width = '100%';
  }
  const caption = document.createElement('span');
  caption.className = 'image-caption';
  caption.textContent = image.title;
  frame.append(image, caption);

  return frame;
}
