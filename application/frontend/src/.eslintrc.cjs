// application/frontend/src/.eslintrc.cjs
module.exports = {
  root: true,
  env: { browser: true, es2022: true, node: true },

  // Parser Vue + TS
  parser: "vue-eslint-parser",
  parserOptions: {
    parser: "@typescript-eslint/parser",
    ecmaVersion: "latest",
    sourceType: "module",
    extraFileExtensions: [".vue"],
  },

  extends: [
    "plugin:vue/vue3-recommended",
    "eslint:recommended",
    "@vue/eslint-config-typescript/recommended",
    "plugin:import/recommended",
    "plugin:import/typescript",
    // Lebih simpel utk Nuxt 3: matikan konflik styling via Prettier
    "@vue/eslint-config-prettier",
  ],

  plugins: ["vue", "@typescript-eslint", "import"],

  settings: {
    "import/resolver": {
      // Tetap sediakan resolver TS & Node untuk import hygiene,
      // tapi kita matikan 'no-unresolved' di rules agar CI tidak false positive
      typescript: { alwaysTryTypes: true },
      node: { extensions: [".js", ".jsx", ".ts", ".tsx", ".vue"] },
    },
  },

  ignorePatterns: [
    // Pastikan ESLint TIDAK melint file konfig ini sendiri saat CI hanya melint file yang berubah
    ".eslintrc.cjs",
  ],

  rules: {
    // Hindari duplikat lint var tidak terpakai
    "no-unused-vars": "off",
    "@typescript-eslint/no-unused-vars": ["warn", { argsIgnorePattern: "^_" }],

    // Alias & auto-import Nuxt sering bikin "unresolved" di CI: matikan dulu.
    "import/no-unresolved": "off",

    // Higiene import & gaya umum
    "import/order": ["warn", { "newlines-between": "always" }],
    "eol-last": ["warn", "always"],
    camelcase: "warn",
    "no-console": ["warn", { allow: ["warn", "error"] }],
  },

  // Nuxt pages: izinkan nama komponen single-word seperti `index.vue`
  overrides: [
    {
      files: ["pages/**/*.vue"],
      rules: { "vue/multi-word-component-names": "off" },
    },
  ],
};
