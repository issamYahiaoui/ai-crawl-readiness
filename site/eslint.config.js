import js from "@eslint/js";
import tseslint from "typescript-eslint";

export default tseslint.config(
  { ignores: ["dist/", "node_modules/", "test-results/", "playwright-report/", "ink.js"] },
  js.configs.recommended,
  ...tseslint.configs.strict,
  {
    files: ["playground.js", "site.js"],
    languageOptions: {
      globals: {
        window: "readonly",
        document: "readonly",
        globalThis: "readonly",
        fetch: "readonly",
        Go: "readonly",
        WebAssembly: "readonly",
        URLSearchParams: "readonly",
        console: "readonly",
      },
    },
  },
);
