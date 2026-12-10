export type SiteBackgroundSurface = 'solid' | 'soft' | 'balanced' | 'glass'

export interface SiteBackgroundConfig {
  enabled: boolean
  image: string
  darkImage: string
  defaultSurface: SiteBackgroundSurface
}

const STORAGE_KEY = 'nextpt.site-background.v3'

interface StoredSiteBackgroundPreference {
  enabled?: boolean | null
  surface?: SiteBackgroundSurface | 'default'
}

const DEFAULT_SITE_BACKGROUND_CONFIG: SiteBackgroundConfig = {
  enabled: false,
  image: '',
  darkImage: '',
  defaultSurface: 'solid'
}

function isSurface(value: unknown): value is SiteBackgroundSurface {
  return value === 'solid' || value === 'soft' || value === 'balanced' || value === 'glass'
}

function normalizeSurface(value: unknown): SiteBackgroundSurface {
  return isSurface(value) ? value : 'solid'
}

export function useSiteBackground() {
  const colorMode = useColorMode()
  const siteApi = useSite()

  const siteConfig = useState<SiteBackgroundConfig>('site-bg-config', () => ({ ...DEFAULT_SITE_BACKGROUND_CONFIG }))
  const loaded = useState<boolean>('site-bg-loaded', () => false)
  const loading = useState<boolean>('site-bg-loading', () => false)
  const userEnabled = useState<boolean | null>('site-bg-user-enabled', () => null)
  const userSurface = useState<SiteBackgroundSurface | 'default'>('site-bg-user-surface', () => 'default')
  const restored = useState<boolean>('site-bg-restored', () => false)

  const isSiteConfigured = computed(() => Boolean(siteConfig.value.enabled && siteConfig.value.image.trim()))
  const defaultSurface = computed<SiteBackgroundSurface>(() => normalizeSurface(siteConfig.value.defaultSurface))
  const enabled = computed(() => userEnabled.value ?? true)
  const surface = computed<SiteBackgroundSurface>(() => userSurface.value === 'default' ? defaultSurface.value : userSurface.value)
  const isUsingSiteDefault = computed(() => userEnabled.value === null && userSurface.value === 'default')
  const isDarkMode = computed(() => colorMode.value === 'dark')
  const hasDedicatedDarkImage = computed(() => Boolean(siteConfig.value.darkImage.trim()))
  const activeUrl = computed(() => {
    if (!isSiteConfigured.value || !enabled.value) return ''
    if (isDarkMode.value && hasDedicatedDarkImage.value) {
      return siteConfig.value.darkImage.trim()
    }
    return siteConfig.value.image.trim()
  })
  const shouldDimInDark = computed(() => isDarkMode.value && !hasDedicatedDarkImage.value)
  const hasBackground = computed(() => Boolean(isSiteConfigured.value && enabled.value && activeUrl.value))

  function persist() {
    if (!import.meta.client) return
    try {
      const payload: StoredSiteBackgroundPreference = {
        enabled: userEnabled.value,
        surface: userSurface.value
      }
      localStorage.setItem(STORAGE_KEY, JSON.stringify(payload))
    } catch {
      // Ignore storage failures in restricted browsing contexts.
    }
  }

  function restore() {
    if (!import.meta.client || restored.value) return
    restored.value = true
    try {
      const raw = localStorage.getItem(STORAGE_KEY)
      if (!raw) return
      const parsed = JSON.parse(raw) as StoredSiteBackgroundPreference
      if (typeof parsed.enabled === 'boolean' || parsed.enabled === null) {
        userEnabled.value = parsed.enabled
      }
      if (parsed.surface === 'default' || isSurface(parsed.surface)) {
        userSurface.value = parsed.surface
      }
    } catch {
      // Fall back to site defaults on malformed storage.
    }
  }

  async function loadSiteBackground(force = false) {
    if (loading.value || (loaded.value && !force)) return
    loading.value = true
    try {
      const data = await siteApi.getBackground()
      siteConfig.value = {
        enabled: Boolean(data?.enabled),
        image: String(data?.image || '').trim(),
        darkImage: String(data?.darkImage || '').trim(),
        defaultSurface: normalizeSurface(data?.defaultSurface)
      }
      loaded.value = true
    } catch {
      // Keep graceful fallback when background config cannot be fetched.
    } finally {
      loading.value = false
    }
  }

  function resetSiteBackgroundState() {
    siteConfig.value = { ...DEFAULT_SITE_BACKGROUND_CONFIG }
    loaded.value = false
  }

  function setEnabled(value: boolean) {
    userEnabled.value = value
    persist()
  }

  function setSurface(value: SiteBackgroundSurface | 'default') {
    userSurface.value = value
    persist()
  }

  function resetToSiteDefault() {
    userEnabled.value = null
    userSurface.value = 'default'
    persist()
  }

  return {
    siteConfig: readonly(siteConfig),
    isSiteConfigured,
    defaultSurface,
    enabled,
    surface,
    isUsingSiteDefault,
    activeUrl,
    shouldDimInDark,
    hasBackground,
    restore,
    loadSiteBackground,
    resetSiteBackgroundState,
    setEnabled,
    setSurface,
    resetToSiteDefault
  }
}
