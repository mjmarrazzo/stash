// tailwind.config.cjs — Stash "Hairline Hybrid"
module.exports = {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  darkMode: 'class',
  theme: {
    fontFamily: {
      sans: ['Geist', 'system-ui', 'sans-serif'],
      mono: ['Geist Mono', 'ui-monospace', 'monospace']
    },
    extend: {
      colors: {
        page: 'rgb(var(--page) / <alpha-value>)',
        surface: {
          DEFAULT: 'rgb(var(--surface) / <alpha-value>)',
          2: 'rgb(var(--surface-2) / <alpha-value>)'
        },
        edge: {
          DEFAULT: 'rgb(var(--edge) / <alpha-value>)',
          strong: 'rgb(var(--edge-strong) / <alpha-value>)'
        },
        ink: {
          DEFAULT: 'rgb(var(--ink) / <alpha-value>)',
          sub: 'rgb(var(--ink-sub) / <alpha-value>)',
          faint: 'rgb(var(--ink-faint) / <alpha-value>)'
        },
        accent: {
          DEFAULT: 'rgb(var(--accent) / <alpha-value>)',
          ink: 'rgb(var(--accent-ink) / <alpha-value>)',
          soft: 'rgb(var(--accent-soft) / <alpha-value>)'
        },
        danger: 'rgb(var(--danger) / <alpha-value>)',
        warn: 'rgb(var(--warn) / <alpha-value>)',
        skel: {
          1: 'rgb(var(--skel-1) / <alpha-value>)',
          2: 'rgb(var(--skel-2) / <alpha-value>)'
        }
      },
      fontSize: {
        display: ['30px', { lineHeight: '1.2', letterSpacing: '-0.02em', fontWeight: '600' }],
        title: ['17px', { lineHeight: '1.3', letterSpacing: '-0.01em', fontWeight: '600' }],
        body: ['14px', { lineHeight: '1.55' }],
        label: ['13.5px', { lineHeight: '1.4', letterSpacing: '-0.005em', fontWeight: '500' }],
        caption: ['12px', { lineHeight: '1.5' }],
        meta: ['10.5px', { lineHeight: '1.4' }], // mono
        tag: ['9.5px', { letterSpacing: '0.08em' }] // mono, uppercase
      },
      borderRadius: { card: '12px', field: '8px', btn: '7px', chip: '6px', tag: '5px' },
      boxShadow: {
        card: '0 1px 2px rgb(0 0 0 / 0.04)',
        pop: '0 8px 24px rgb(0 0 0 / 0.12)',
        modal: '0 24px 60px rgb(0 0 0 / 0.25)',
        glow: '0 0 18px rgb(132 167 255 / 0.30)' // dark-mode primary only
      },
      keyframes: {
        shimmer: { '0%': { backgroundPosition: '100% 0' }, '100%': { backgroundPosition: '-100% 0' } },
        blink: { '0%, 55%': { opacity: '1' }, '56%, 100%': { opacity: '0' } },
        modalIn: {
          from: { opacity: '0', transform: 'translateY(6px) scale(0.985)' },
          to: { opacity: '1', transform: 'none' }
        },
        fadeIn: { from: { opacity: '0' }, to: { opacity: '1' } },
        sheetIn: {
          from: { opacity: '0', transform: 'translateY(48px)' },
          to: { opacity: '1', transform: 'none' }
        },
        toastIn: {
          from: { opacity: '0', transform: 'translateY(8px)' },
          to: { opacity: '1', transform: 'none' }
        }
      },
      animation: {
        shimmer: 'shimmer 1.4s linear infinite',
        blink: 'blink 1.1s step-end infinite',
        modalIn: 'modalIn 0.18s ease',
        fadeIn: 'fadeIn 0.15s ease',
        sheetIn: 'sheetIn 0.22s ease',
        toastIn: 'toastIn 0.2s ease'
      }
    }
  },
  plugins: []
};
