# Cars API (Go)

A simple REST API to query and manage cars (SQLite), with interactive documentation and authentication on write operations.

**Live demo:** [https://golang-d1-api-08.onrender.com/docs](https://golang-d1-api-08.onrender.com/docs)

> **Note:** on the free plan, the server spins down after idle time. The first request may take about 1 minute.

`GET` requests do **not** require a key. Create, update, delete, and reset **do** require the `X-API-Key` header.

- **On the live deploy**, the key is: `123`
- **On your machine**, the key is whatever you set when starting the API (see Option 3)

---

## OPTION 1. Try it in the browser (easiest)

1. Open: [https://golang-d1-api-08.onrender.com/docs](https://golang-d1-api-08.onrender.com/docs)
2. At the top, make sure the selected server is **Render** (`https://golang-d1-api-08.onrender.com`).
3. To view data only:
   - Open `GET /carros`
   - Click **Try it out** → **Execute**
4. To create/update/delete:
   - Click **Authorize**
   - Enter `123`
   - Confirm with **Authorize** → **Close**
   - Pick an operation (e.g. `POST /carros`) → **Try it out** → fill in the JSON → **Execute**

Done — the response shows up on the same page.

---

## OPTION 2. Try it in Postman

1. Create a request with base URL: `https://golang-d1-api-08.onrender.com`
2. Quick examples:
   - **List cars:** `GET` `https://golang-d1-api-08.onrender.com/carros`
   - **Get by id:** `GET` `https://golang-d1-api-08.onrender.com/carros/1`
   - **Get by parameter:** `GET` `https://golang-d1-api-08.onrender.com/carros?marca=honda`
   - **Create a car:** `POST` `https://golang-d1-api-08.onrender.com/carros`
3. For write routes (`POST`, `PUT`, `PATCH`, `DELETE`, `POST /reset`):
   - Open the **Headers** tab
   - Key: `X-API-Key`
   - Value: `123`
4. For `POST` / `PUT` / `PATCH`, use body **raw** → **JSON**, for example:

```json
{
  "marca": "Toyota",
  "modelo": "Corolla",
  "ano": 2020
}
```

5. Click **Send** and check the status and JSON response.

Visual docs (optional): the same browser UI at `/docs`.

---

## OPTION 3. Run it on your computer (from GitHub)

### What you need
- Windows (the repo executable is `bin/api.exe`)
- Git (or download the repository ZIP)

### Steps

1. Clone the repository (or download the ZIP and extract it):

```bash
git clone https://github.com/hipolitorodrigues/Golang_d1_API_08.git
cd Golang_d1_API_08
```

2. From the **project root** (where the `bin/` and `data/` folders are), set **any** key and start the EXE:

**Windows (PowerShell):**

```powershell
$env:API_KEY="your-secret-key"; .\bin\api.exe
```

3. Open in your browser: [http://localhost:8080/docs](http://localhost:8080/docs)

4. In `/docs`, use the server dropdown and choose **Servidor local** (local server).

5. In **Authorize**, use the same key you set in `API_KEY` (in the example above: `your-secret-key`).

### Optional: start from source (`main.go`)

Only if you want to run from source code (requires [Go](https://go.dev/dl/) installed):

**Windows (PowerShell):**

```powershell
$env:API_KEY="your-secret-key"; go run .\cmd\api\main.go
```

**macOS / Linux:**

```bash
export API_KEY="your-secret-key"; go run cmd/api/main.go
```

---

## OPTION 4. Use the web UI (GitHub Pages)

1. Open: [https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/](https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/)
2. For write actions, use the demo key `123` in the **X-API-Key** field.
3. List, filter, create, edit, delete, or reset from the page.

> **Note:** this UI is a convenience front end. It may **not** expose every method available in the API. For the full surface (including operations the UI omits), use **OPTION 1** (`/docs`) or **OPTION 2** (Postman).

---

## What this API does

| Action | Route | Key required? |
|------|------|-------------------|
| Home page | `GET /` | No |
| List cars | `GET /carros` | No |
| Get car | `GET /carros/{id}` | No |
| Create / update / delete | `POST` `PUT` `PATCH` `DELETE` `/carros...` | Yes |
| Restore database | `POST /reset` | Yes |
| Documentation | `GET /docs` | No |

Stack: **Go**, **SQLite**, **OpenAPI / Swagger UI** docs, authentication via **`X-API-Key`** header.
