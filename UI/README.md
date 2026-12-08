# Static UI — Cars API

**HTML + Tailwind CSS + HTMX** interface (+ minimal vanilla JS) for the Cars API.

- **Live UI (GitHub Pages):** [https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/](https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/)
- **API (Render):** [https://golang-d1-api-08.onrender.com/docs](https://golang-d1-api-08.onrender.com/docs)
- **Demo write key:** `123`

This UI talks to the Render API above. It is a convenience front end and may **not** expose every method available in the API. For the full API surface, use the Swagger docs at `https://golang-d1-api-08.onrender.com/docs` or a client such as Postman.

## How to test locally

Open `index.html` with a simple static server (`file://` may limit `fetch`):

```powershell
cd UI
python -m http.server 5500
```

Then open: http://localhost:5500

## What the UI does

- List cars (`GET /carros`)
- Filter by brand (`marca`)
- Create (`POST`), edit (`PUT`), delete (`DELETE`)
- Reset the database (`POST /reset`)
- `X-API-Key` field (saved in the browser `localStorage`)

## Important: CORS

Because the UI on **GitHub Pages** and the API on **Render** use different origins, the browser requires **CORS** on the API.

Without CORS headers from the API, the UI shows a network/CORS error. The companion Go API should expose a CORS middleware (for study, `Access-Control-Allow-Origin: *` is fine).
