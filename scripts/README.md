# Repository scripts

Scripts under this directory run in Node.js and use Node.js built-in modules for file and process operations. The local Biome configuration turns off `noNodejsModules` here; frontend code keeps the rule enabled. The generated `docs/decisions.md` is excluded from Biome formatting and is checked by `pnpm run docs:index:check` instead.
