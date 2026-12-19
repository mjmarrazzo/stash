module.exports = {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  darkMode: 'class',
  theme: {
    fontFamily: {
      sans: ['Geist Variable', 'system-ui', 'sans-serif'],
      mono: ['ui-monospace', 'monospace']
    },
    extend: {
      colors: {
        page: 'var(--page)',
        surface: 'var(--surface)',
        muted: 'var(--muted)',
        edge: 'var(--edge)',
        ink: 'var(--ink)',
        sub: 'var(--sub)',
        accent: 'var(--accent)',
        tint: 'var(--tint)',
        danger: 'var(--danger)',
        warn: 'var(--warn)'
      }
    }
  }
};
