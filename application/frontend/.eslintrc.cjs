module.exports = {
  root: true,
  env: { browser: true, es2022: true, node: true },
  extends: [
    "plugin:vue/vue3-recommended",
    "eslint:recommended",
    "@vue/eslint-config-typescript/recommended",
    "plugin:import/recommended",
    "plugin:import/typescript",
    "plugin:prettier/recommended",
  ],
  rules: {
    "import/order": ["warn", { "newlines-between": "always" }],
    "no-unused-vars": ["warn", { argsIgnorePattern: "^_" }],
    "eol-last": ["warn", "always"],
    camelcase: "warn",
    "no-console": ["warn", { allow: ["warn", "error"] }],
  },
};
