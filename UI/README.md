# Static UI — Cars API

**HTML + Tailwind CSS + HTMX** interface (+ minimal vanilla JS) for the API hosted on Render.

- **API:** `https://golang-d1-api-08.onrender.com`
- **Demo write key:** `123`
- **Ready for GitHub Pages:** publish the contents of this `UI/` folder (or set Pages root to `/UI`).

## How to test locally

Open `index.html` with a simple static server (`file://` may limit `fetch`):

```powershell
cd UI
python -m http.server 5500
```

Then open: http://localhost:5500

(Use the project's `env01` virtualenv if you prefer that Python environment.)

## What the UI does

- List cars (`GET /carros`)
- Filter by brand (`marca`)
- Create (`POST`), edit (`PUT`), delete (`DELETE`)
- Reset the database (`POST /reset`)
- `X-API-Key` field (saved in the browser `localStorage`)

## Important: CORS

Because the UI on **GitHub Pages** and the API on **Render** use different origins, the browser requires **CORS** on the API.

Without CORS headers from the API, the UI shows a network/CORS error. The companion Go API should expose a CORS middleware (for study, `Access-Control-Allow-Origin: *` is fine).
