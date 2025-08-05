import { createResolver } from "@nuxt/kit";
import { fileURLToPath } from 'node:url'
import vuetify, { transformAssetUrls } from "vite-plugin-vuetify";

const { resolve } = createResolver(import.meta.url);

// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  // Enable server-side rendering
  ssr: false,

  // TypeScript configuration
  typescript: {
    shim: false,
    tsConfig: {
      compilerOptions: {
        paths: {
          '@images/*': ['../assets/images/*'],
        },
      },
    },
  },

  vite: {
    define: { 'process.env': {} },

    resolve: {
      alias: {
        '@images': fileURLToPath(new URL('./assets/images/', import.meta.url)),
      }
    }
  },

  css: ['vuetify/styles'],

  // Vuetify build configuration
  build: {
    transpile: ["vuetify"],
  },

  // Modules
  modules: ["@pinia/nuxt"],

  // Application metadata
  app: {
    head: {
      title:
        "WIKA Transformation Office - Transformation Office",
    },
  },


  // Nitro configuration
  nitro: {
    serveStatic: true,
  },

  // Dev server handlers
  devServerHandlers: [],

  runtimeConfig: {
    // The private keys which are only available server-side
    appSecret: process.env.SC_KEYZ,
    //urlBe: process.env.ENDPOINT_BE || 'http://10.4.0.135:5011/api',
    //urlBe: 'http://backend:5011/api',
    urlBe: process.env.ENDPOINT_BACKEND,

    ssoWzone: process.env.SSO_URL,

    // Keys within public are also exposed client-side
    public: {
      esbApiBase: 'https://api.wika.co.id/services/',
      
    }
  },

  compatibilityDate: "2024-09-06",
});

console.log(`ENV SC_KEY: ${process.env.SC_KEYZ}`);
console.log(`ENV URL_BE: ${process.env.ENDPOINT_BACKEND}`);
console.log(`ENV SSOWZONE: ${process.env.SSO_URL}`);