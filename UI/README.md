# UI estática — API de Carros

Interface **HTML + Tailwind CSS + HTMX** (+ JS vanilla mínimo) para a API hospedada no Render.

- **API:** `https://golang-d1-api-08.onrender.com`
- **Chave de demonstração (escrita):** `123`
- **Pasta pronta para GitHub Pages:** publique o conteúdo desta pasta `UI/` (ou configure Pages com root = `/UI`).

## Como testar localmente

Abra `index.html` com um servidor estático simples (abrir via `file://` pode limitar `fetch`):

```powershell
cd UI
python -m http.server 5500
```

Depois acesse: http://localhost:5500

(Use o `env01` do projeto se preferir o Python do ambiente virtual.)

## O que a UI faz

- Listar carros (`GET /carros`)
- Filtrar por marca
- Criar (`POST`), editar (`PUT`), excluir (`DELETE`)
- Reset do banco (`POST /reset`)
- Campo `X-API-Key` (salvo no `localStorage` do navegador)

## Importante: CORS

Como a UI no **GitHub Pages** e a API no **Render** estão em domínios diferentes, o navegador exige **CORS** na API.

**Hoje a API ainda não envia headers CORS.** Sem esse ajuste no backend, a UI mostra erro de rede/CORS.

Não alterei o código da API (conforme a demanda). Quando quiser, peça explicitamente o middleware CORS no Go.
