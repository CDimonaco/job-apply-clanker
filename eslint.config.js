import js from "@eslint/js";
import globals from "globals";

export default [
  { ignores: ["internal/server/web/static/vendor/**"] },
  js.configs.recommended,
  {
    files: ["internal/server/web/static/js/**/*.js"],
    languageOptions: { globals: globals.browser },
  },
  {
    files: ["internal/server/web/test/**/*.js"],
    languageOptions: { globals: globals.node },
  },
];
