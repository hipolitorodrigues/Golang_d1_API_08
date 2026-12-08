# UI estática — API de Carros

Interface **HTML + Tailwind CSS + HTMX** (+ JS vanilla mínimo) para a API de Carros.

- **UI online (GitHub Pages):** [https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/](https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/)
- **API (Render):** [https://golang-d1-api-08.onrender.com/docs](https://golang-d1-api-08.onrender.com/docs)
- **Chave de demonstração (escrita):** `123`

Esta UI interage com a API no Render. É um front end de conveniência e pode **não** expor todos os métodos disponíveis na API. Para a superfície completa, use a documentação em `https://golang-d1-api-08.onrender.com/docs` ou um cliente como o Postman.

## Como testar localmente

Abra `index.html` com um servidor estático simples (abrir via `file://` pode limitar `fetch`):

```powershell
cd UI
python -m http.server 5500
```

Depois acesse: http://localhost:5500

## O que a UI faz

- Listar carros (`GET /carros`)
- Filtrar por marca
- Criar (`POST`), editar (`PUT`), excluir (`DELETE`)
- Reset do banco (`POST /reset`)
- Campo `X-API-Key` (salvo no `localStorage` do navegador)

## Importante: CORS

Como a UI no **GitHub Pages** e a API no **Render** estão em domínios diferentes, o navegador exige **CORS** na API.

Sem headers CORS na API, a UI mostra erro de rede/CORS. A API companheira em Go deve expor um middleware CORS (para estudo, `Access-Control-Allow-Origin: *` serve).
