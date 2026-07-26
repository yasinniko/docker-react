# AGENTS.md

## Cursor Cloud specific instructions

This repo is a single **Create React App (CRA)** frontend (React 18 + `react-scripts` 5). There is no backend, database, or external service. Standard commands live in `package.json` and `README.md`.

### Services

| Service | Run (dev) | Port | Notes |
|---|---|---|---|
| frontend (CRA) | `npm start` | 3000 | Only service. Hot-reload works out of the box. |

### Running / testing notes

- Run the dev server with `BROWSER=none npm start` so CRA does not try to launch a browser in the headless VM.
- Run tests non-interactively with `CI=true npm test` — plain `npm test` starts Jest in interactive watch mode and will not exit.
- CRA prints a `babel-preset-react-app` / `@babel/plugin-proposal-private-property-in-object` warning and a "browserslist is old" warning on start/test. These are harmless and not errors.
- Lint runs automatically as part of `npm start` / `npm run build` (CRA's built-in ESLint via the `react-app` config); there is no separate lint script.
- `.travis.yml` invokes `npm run test -- --coverge` (a typo for `--coverage`); it is only used by Travis CI and is unrelated to local dev.
