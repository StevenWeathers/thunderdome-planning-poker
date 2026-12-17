import { defineConfig } from 'vitest/config';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { playwright } from '@vitest/browser-playwright';
import path from 'path';

export default defineConfig({
  // set by scripts/test-parallel.mjs, one per shard
  cacheDir: process.env.VITE_CACHE_DIR || undefined,
  plugins: [
    svelte({
      hot: !process.env.VITEST,
      compilerOptions: {
        dev: true,
      },
    }),
  ],
  // found only once a test loads the highlighter, which would reload the run
  optimizeDeps: {
    include: [
      'prismjs',
      'katex',
      'dompurify',
      'mermaid',
      'prismjs/components/prism-bash.js',
      'prismjs/components/prism-c.js',
      'prismjs/components/prism-cpp.js',
      'prismjs/components/prism-diff.js',
      'prismjs/components/prism-go.js',
      'prismjs/components/prism-java.js',
      'prismjs/components/prism-json.js',
      'prismjs/components/prism-markdown.js',
      'prismjs/components/prism-objectivec.js',
      'prismjs/components/prism-powershell.js',
      'prismjs/components/prism-python.js',
      'prismjs/components/prism-rust.js',
      'prismjs/components/prism-sql.js',
      'prismjs/components/prism-swift.js',
      'prismjs/components/prism-typescript.js',
      'prismjs/components/prism-yaml.js',
    ],
  },
  server: {
    fs: {
      allow: [
        '.',
        path.resolve(__dirname, './node_modules/vitest-browser-svelte'),
        path.resolve(__dirname, './node_modules/@vitest/browser'),
      ],
    },
  },
  test: {
    globals: true,
    ui: false,
    browser: {
      provider: playwright({
        launchOptions: {
          headless: true,
          args: ['--headless=new', '--disable-gpu', '--no-sandbox'],
        },
      }),
      enabled: true,
      instances: [{ browser: 'chromium' }],
    },
    setupFiles: ['vitest-browser-svelte', './vitest.setup.ts'],
    include: ['src/**/*.test.ts', 'src/**/__tests__/*.test.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'json', 'html'],
      exclude: ['node_modules/', 'src/setupTests.ts', 'src/i18n/**'],
    },
  },
});
