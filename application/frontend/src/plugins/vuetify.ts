// plugins/vuetify.ts

import { createVuetify } from 'vuetify'
import '@mdi/font/css/materialdesignicons.css'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'

// Register komponen tambahan (bukan bagian default Vuetify)
import { VTimePicker, VTreeview } from 'vuetify/components'
import { VueDraggableNext } from 'vue-draggable-next'

// Library eksternal
import PerfectScrollbar from 'vue3-perfect-scrollbar'
import VueTablerIcons from 'vue-tabler-icons'
import VueEasyLightbox from 'vue-easy-lightbox'
import VueScrollTo from 'vue-scrollto'
import { createI18n } from 'vue-i18n'
import messages from '@/utils/locales/messages'

// Theme
import { BLUE_THEME } from '@/theme/LightTheme'
import {
  DARK_BLUE_THEME,
  DARK_AQUA_THEME,
  DARK_ORANGE_THEME,
  DARK_PURPLE_THEME,
  DARK_GREEN_THEME,
  DARK_CYAN_THEME,
} from '@/theme/DarkTheme'

// Mock data (pastikan ini hanya di-import saat development)
import '@/_mockApis'
import 'vue3-carousel/dist/carousel.css'
import '@/assets/scss/style.scss'

export default defineNuxtPlugin((nuxtApp) => {
  // Konfigurasi Vuetify
  const vuetify = createVuetify({
    components: {
      ...components,
      VTimePicker,
      VTreeview,
      draggable: VueDraggableNext,
    },
    directives,
    theme: {
      defaultTheme: 'BLUE_THEME',
      themes: {
        BLUE_THEME,
        DARK_BLUE_THEME,
        DARK_AQUA_THEME,
        DARK_ORANGE_THEME,
        DARK_PURPLE_THEME,
        DARK_GREEN_THEME,
        DARK_CYAN_THEME,
      },
    },
    defaults: {
      VCard: {
        rounded: 'xl',
        elevation: 10,
      },
      VTextField: {
        variant: 'outlined',
        density: 'comfortable',
        color: 'primary',
      },
      VTextarea: {
        variant: 'outlined',
        density: 'comfortable',
        color: 'primary',
      },
      VSelect: {
        variant: 'outlined',
        density: 'comfortable',
        color: 'primary',
      },
      VListItem: {
        minHeight: '45px',
      },
      VTooltip: {
        location: 'top',
      },
      VBtn: {
        style: 'text-transform: capitalize; letter-spacing:0',
        rounded: 'md',
      },
    },
  })

  // Konfigurasi i18n
  const i18n = createI18n({
    legacy: false, // gunakan composition API
    locale: 'en',
    messages,
    fallbackLocale: 'en',
    missingWarn: false,
    fallbackWarn: false,
  })

  // Use Plugins
  nuxtApp.vueApp.use(vuetify)
  nuxtApp.vueApp.use(PerfectScrollbar)
  nuxtApp.vueApp.use(VueTablerIcons)
  nuxtApp.vueApp.use(i18n)
  nuxtApp.vueApp.use(VueEasyLightbox)
  nuxtApp.vueApp.use(VueScrollTo, {
    duration: 1000,
    easing: 'ease',
    offset: -50,
  })

})
