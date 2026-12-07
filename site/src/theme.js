import { defineTheme } from '@astryxdesign/core/theme';
import { neutralTheme } from '@astryxdesign/theme-neutral';

// Colours follow the sky, which page.css sets for the hour it is in the Night section.
const round = "'Zen Maru Gothic', ui-rounded, sans-serif";

export const aniTvTheme = defineTheme({
  name: 'ani-tv',
  extends: neutralTheme,
  tokens: {
    '--color-background-body': 'var(--sky, #F8D3DA)',
    '--color-background-surface': 'var(--sky, #F8D3DA)',
    '--color-text-primary': 'var(--ink, #221A3D)',
    '--color-text-secondary': 'var(--ink, #221A3D)',
    '--color-accent': 'var(--ink, #221A3D)',
    '--color-on-accent': 'var(--sky, #F8D3DA)',
    '--font-family-body': round,
    '--font-family-heading': round,
    '--font-family-code': "'JetBrains Mono Variable', ui-monospace, monospace",
  },
});
