import { computed, ref, watchEffect } from 'vue'
import { darkTheme, useOsTheme, type GlobalThemeOverrides } from 'naive-ui'

// Tokens come from context/09_Design_System.md; keep both in sync.

export type ThemeMode = 'auto' | 'light' | 'dark'
const KEY = 'remi-theme'

function readMode(): ThemeMode {
  try {
    const v = localStorage.getItem(KEY)
    return v === 'light' || v === 'dark' ? v : 'auto'
  } catch {
    return 'auto' // storage can be blocked; the system preference still works
  }
}

const mode = ref<ThemeMode>(readMode())

export function useTheme() {
  const os = useOsTheme()
  const isDark = computed(() => (mode.value === 'auto' ? os.value === 'dark' : mode.value === 'dark'))

  watchEffect(() => {
    document.documentElement.dataset.theme = isDark.value ? 'dark' : 'light'
  })

  function setMode(m: ThemeMode) {
    mode.value = m
    try {
      if (m === 'auto') localStorage.removeItem(KEY)
      else localStorage.setItem(KEY, m)
    } catch {
      /* ignore */
    }
  }

  const theme = computed(() => (isDark.value ? darkTheme : null))
  const overrides = computed(() => (isDark.value ? dark : light))
  return { mode, isDark, setMode, theme, overrides }
}

const shared = {
  fontFamily: "'Dosis', ui-rounded, system-ui, sans-serif",
  fontWeight: '700',
  fontWeightStrong: '800',
  fontSize: '16px',
  fontSizeMedium: '16px',
  borderRadius: '14px',
  borderRadiusSmall: '10px',
  heightMedium: '40px',
}

// Card padding comes from --space in app.css so it can shrink on phones.
const Card = { titleFontSizeMedium: '22px', titleFontWeight: '800' }

const light: GlobalThemeOverrides = {
  common: {
    ...shared,
    // #A855F7 with white text is 3.96:1; the stronger shade passes AA (5.38:1).
    primaryColor: '#9333EA',
    primaryColorHover: '#A855F7',
    primaryColorPressed: '#7E22CE',
    primaryColorSuppl: '#A855F7',
    errorColor: '#F43F5E',
    textColorBase: '#40204F',
    textColor1: '#40204F',
    textColor2: '#40204F',
    textColor3: 'rgba(64, 32, 79, 0.65)',
    placeholderColor: 'rgba(64, 32, 79, 0.45)',
    bodyColor: 'transparent',
    cardColor: 'rgba(255, 255, 255, 0.55)',
    modalColor: 'rgba(255, 255, 255, 0.62)',
    popoverColor: 'rgba(255, 255, 255, 0.9)',
    inputColor: 'rgba(255, 255, 255, 0.7)',
    borderColor: 'rgba(168, 85, 247, 0.25)',
    dividerColor: 'rgba(168, 85, 247, 0.15)',
  },
  Card,
  Calendar: { dateColorCurrent: '#9333EA', cellColorHover: 'rgba(233, 213, 255, 0.45)' },
}

const dark: GlobalThemeOverrides = {
  common: {
    ...shared,
    primaryColor: '#A855F7',
    primaryColorHover: '#C084FC',
    primaryColorPressed: '#9333EA',
    primaryColorSuppl: '#C084FC',
    errorColor: '#FB7185',
    textColorBase: '#F1E4FF',
    textColor1: '#F1E4FF',
    textColor2: '#F1E4FF',
    textColor3: 'rgba(241, 228, 255, 0.65)',
    placeholderColor: 'rgba(241, 228, 255, 0.4)',
    bodyColor: 'transparent',
    cardColor: 'rgba(37, 28, 58, 0.55)',
    modalColor: 'rgba(37, 28, 58, 0.66)',
    popoverColor: 'rgba(37, 28, 58, 0.92)',
    inputColor: 'rgba(241, 228, 255, 0.06)',
    borderColor: 'rgba(241, 228, 255, 0.14)',
    dividerColor: 'rgba(241, 228, 255, 0.10)',
  },
  // Dark text on #A855F7 is 4.54:1 (AA); white would be 3.96:1.
  Button: {
    textColorPrimary: '#191426',
    textColorHoverPrimary: '#191426',
    textColorPressedPrimary: '#191426',
    textColorFocusPrimary: '#191426',
  },
  Card,
  Calendar: { dateColorCurrent: '#A855F7', cellColorHover: 'rgba(168, 85, 247, 0.12)' },
}
