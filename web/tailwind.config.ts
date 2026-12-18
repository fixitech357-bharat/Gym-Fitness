import type { Config } from 'tailwindcss';

const config: Config = {
  content: ['./src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        navy: {
          950: '#050A14',
          900: '#0B1220',
          800: '#111B2E',
          700: '#1A2740',
          600: '#2A3A57',
        },
        lime: {
          300: '#A3E635',
          400: '#84CC16',
          500: '#6FCF3F',
          600: '#4FA82A',
        },
      },
      boxShadow: {
        soft: '0 1px 2px rgba(15,23,42,.04), 0 8px 30px rgba(15,23,42,.06)',
        glow: '0 0 0 1px rgba(111,207,63,.25), 0 12px 40px rgba(111,207,63,.18)',
      },
      borderRadius: {
        '4xl': '2rem',
      },
      keyframes: {
        fadeUp: {
          '0%': { opacity: '0', transform: 'translateY(12px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' },
        },
        pulseSoft: {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '.55' },
        },
      },
      animation: {
        'fade-up': 'fadeUp .5s cubic-bezier(.2,.7,.2,1) both',
        'pulse-soft': 'pulseSoft 1.6s ease-in-out infinite',
      },
    },
  },
  plugins: [],
};
export default config;
