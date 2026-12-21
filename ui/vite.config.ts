import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// https://vite.dev/config/
export default defineConfig({
  resolve: {
    dedupe: ['svelte', 'katex'],
  },
  plugins: [
    svelte(),
    {
      // KaTeX lists each font three times over, and woff2 is read by every browser the app runs in. The rest would
      // triple what the binary carries.
      name: 'katex-woff2-only',
      enforce: 'pre',
      transform(code: string, id: string) {
        if (!id.endsWith('katex.min.css')) {
          return null;
        }

        return code.replace(/,url\([^)]*\) format\("(?:woff|truetype)"\)/g, '');
      },
    },
    {
      name: 'alter-js-css-tags-for-nonce-and-path-prefix',
      apply: 'build',
      transformIndexHtml: {
        order: 'post',
        handler(html: string) {
          return html
            .replace(
              /<script type="module" crossorigin src="/g,
              '<script type="module" nonce="{{.Nonce}}" src="{{.UIConfig.AppConfig.PathPrefix}}',
            )
            .replace(
              /<link rel="modulepreload" crossorigin href="/g,
              '<link rel="modulepreload" nonce="{{.Nonce}}" href="{{.UIConfig.AppConfig.PathPrefix}}',
            )
            .replace(
              /<link rel="stylesheet" crossorigin href="/g,
              '<link rel="stylesheet" nonce="{{.Nonce}}" href="{{.UIConfig.AppConfig.PathPrefix}}',
            );
        },
      },
    },
  ],
  css: {
    postcss: './postcss.config.js',
  },
  experimental: {
    // resolve lazy chunks, and the fonts stylesheets name, relative to the importing file so they work under a PathPrefix
    renderBuiltUrl(_filename, { hostType }) {
      return hostType === 'html' ? undefined : { relative: true };
    },
  },
  build: {
    // the Go binary embeds dist, so CI, which releases are built from, leaves the maps out
    sourcemap: !process.env.CI,
    // the CSP allows fonts from the app itself and not from data:
    assetsInlineLimit: (file: string) => (/\.(woff2?|ttf)$/.test(file) ? false : undefined),
  },
});
