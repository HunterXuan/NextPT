export const siteThemes = [
  { id: 'teal', primary: 'teal', accent: 'cyan', neutral: 'slate', swatch: '#0d9488' },
  { id: 'green', primary: 'green', accent: 'teal', neutral: 'zinc', swatch: '#16a34a' },
  { id: 'sky', primary: 'sky', accent: 'teal', neutral: 'slate', swatch: '#0284c7' },
  { id: 'indigo', primary: 'indigo', accent: 'cyan', neutral: 'slate', swatch: '#4f46e5' },
  { id: 'violet', primary: 'violet', accent: 'indigo', neutral: 'zinc', swatch: '#7c3aed' },
  { id: 'rose', primary: 'rose', accent: 'orange', neutral: 'zinc', swatch: '#e11d48' },
  { id: 'amber', primary: 'amber', accent: 'teal', neutral: 'stone', swatch: '#b45309' },
  { id: 'graphite', primary: 'zinc', accent: 'slate', neutral: 'zinc', swatch: '#52525b' }
] as const

export type SiteTheme = typeof siteThemes[number]['id']
export const siteThemeStorageKey = 'nextpt.site-theme'

export function isSiteTheme(value: unknown): value is SiteTheme {
  return siteThemes.some(theme => theme.id === value)
}

export function resolveSiteTheme(value: unknown): SiteTheme {
  return isSiteTheme(value) ? value : 'teal'
}

const shades = [50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950]

// Root variables also reach teleported dialogs and cached workspace pages.
export const siteThemeStyles = siteThemes.map(theme => {
  const variables = shades.flatMap(shade => [
    `--ui-color-primary-${shade}:var(--color-${theme.primary}-${shade});`,
    `--ui-color-neutral-${shade}:var(--color-${theme.neutral}-${shade});`
  ]).join('')
  const lightShade = theme.id === 'graphite' ? 900 : ['teal', 'green', 'amber'].includes(theme.id) ? 700 : 600
  const darkShade = theme.id === 'graphite' ? 100 : 400
  const lightGlowPrimary = theme.id === 'graphite' ? '5%' : '11%'
  const lightGlowAccent = theme.id === 'graphite' ? '3.5%' : '8.5%'
  const darkGlowPrimary = theme.id === 'graphite' ? '8%' : '17%'
  const darkGlowAccent = theme.id === 'graphite' ? '5%' : '12%'
  return `html[data-site-theme="${theme.id}"]{${variables}--ui-primary:var(--ui-color-primary-${lightShade});--app-accent:var(--color-${theme.accent}-500);--app-glow-1:color-mix(in oklab,var(--ui-primary) ${lightGlowPrimary},transparent);--app-glow-2:color-mix(in oklab,var(--app-accent) ${lightGlowAccent},transparent);--app-banner-start:color-mix(in oklab,var(--ui-primary) 9%,#ffffff);--app-banner-mid:color-mix(in oklab,var(--app-accent) 6%,#ffffff);--app-banner-border:color-mix(in oklab,var(--ui-primary) 24%,var(--ui-color-neutral-200));}
html.dark[data-site-theme="${theme.id}"]{--ui-primary:var(--ui-color-primary-${darkShade});--app-accent:var(--color-${theme.accent}-400);--app-glow-1:color-mix(in oklab,var(--ui-primary) ${darkGlowPrimary},transparent);--app-glow-2:color-mix(in oklab,var(--app-accent) ${darkGlowAccent},transparent);--app-banner-start:color-mix(in oklab,var(--ui-primary) 14%,var(--ui-color-neutral-900));--app-banner-mid:color-mix(in oklab,var(--app-accent) 9%,var(--ui-color-neutral-900));--app-banner-border:color-mix(in oklab,var(--ui-primary) 28%,var(--ui-color-neutral-800));}`
}).join('\n')

export function siteThemeBootstrap(defaultTheme: SiteTheme): string {
  return `(function(){var theme=${JSON.stringify(defaultTheme)};try{var saved=localStorage.getItem(${JSON.stringify(siteThemeStorageKey)});if(${JSON.stringify(siteThemes.map(theme => theme.id))}.includes(saved))theme=saved;}catch(e){}document.documentElement.dataset.siteTheme=theme;})();`
}
