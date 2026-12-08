# API de Carros (Go)

API REST simples para consultar e gerenciar carros (SQLite), com documentação interativa e autenticação nas operações de escrita.

**Demo online:** [https://golang-d1-api-08.onrender.com/docs](https://golang-d1-api-08.onrender.com/docs)

> **Dica:** no plano gratuito o servidor “dorme” após um tempo sem uso. A primeira abertura pode levar cerca de 1 minuto.

Consultas (`GET`) **não** precisam de chave. Criar, editar, apagar e reset **precisam** do header `X-API-Key`.

- **No deploy online**, a chave é: `123`
- **No seu computador**, a chave é a que você definir ao iniciar a API (veja a seção 3)

---

## OPÇÃO 1. Testar no navegador (mais fácil)

1. Abra: [https://golang-d1-api-08.onrender.com/docs](https://golang-d1-api-08.onrender.com/docs)
2. No topo, confira se o servidor selecionado é **Render** (`https://golang-d1-api-08.onrender.com`).
3. Para só visualizar dados:
   - Abra `GET /carros`
   - Clique em **Try it out** → **Execute**
4. Para criar/editar/apagar:
   - Clique em **Authorize**
   - Digite `123`
   - Confirme em **Authorize** → **Close**
   - Escolha uma operação (ex.: `POST /carros`) → **Try it out** → preencha o JSON → **Execute**

Pronto: a resposta aparece na própria página.

---

## OPÇÃO 2. Testar no Postman

1. Crie uma request com a URL base: `https://golang-d1-api-08.onrender.com`
2. Exemplos rápidos:
   - **Listar carros:** `GET` `https://golang-d1-api-08.onrender.com/carros`
   - **Buscar por id:** `GET` `https://golang-d1-api-08.onrender.com/carros/1`
   - **Buscar por parâmetro:** `GET` `https://golang-d1-api-08.onrender.com/carros?marca=honda`
   - **Criar carro:** `POST` `https://golang-d1-api-08.onrender.com/carros`
3. Nas rotas de escrita (`POST`, `PUT`, `PATCH`, `DELETE`, `POST /reset`):
   - Aba **Headers**
   - Key: `X-API-Key`
   - Value: `123`
4. Em `POST` / `PUT` / `PATCH`, use body **raw** → **JSON**, por exemplo:

```json
{
  "marca": "Toyota",
  "modelo": "Corolla",
  "ano": 2020
}
```

5. Clique em **Send** e veja o status e o JSON de resposta.

Documentação visual (opcional): a mesma do navegador em `/docs`.

---

## OPÇÃO 3. Rodar no seu computador (a partir do GitHub)

### O que você precisa
- Windows (o executável do repositório é `bin/api.exe`)
- Git (ou download ZIP do repositório)

### Passos

1. Clone o repositório (ou baixe o ZIP e extraia):

```bash
git clone https://github.com/hipolitorodrigues/Golang_d1_API_08.git
cd Golang_d1_API_08
```

2. Na **raiz do projeto** (onde estão as pastas `bin/` e `data/`), defina **qualquer** chave e inicie com o EXE:

**Windows (PowerShell):**

```powershell
$env:API_KEY="sua-chave-secreta"; .\bin\api.exe
```

3. Abra no navegador: [http://localhost:8080/docs](http://localhost:8080/docs)

4. Em `/docs`, no seletor de servidor, escolha **Servidor local**.

5. Em **Authorize**, use a mesma chave que você colocou em `API_KEY` (no exemplo acima: `sua-chave-secreta`).

### Opcional: iniciar pelo código (`main.go`)

Só se quiser rodar a partir do código-fonte (exige [Go](https://go.dev/dl/) instalado):

**Windows (PowerShell):**

```powershell
$env:API_KEY="sua-chave-secreta"; go run .\cmd\api\main.go
```

**macOS / Linux:**

```bash
export API_KEY="sua-chave-secreta"; go run cmd/api/main.go
```

---

## OPÇÃO 4. Usar a interface web (GitHub Pages)

1. Abra: [https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/](https://hipolitorodrigues.github.io/Golang_d1_API_08-UI/)
2. Nas operações de escrita, use a chave de demonstração `123` no campo **X-API-Key**.
3. Liste, filtre, crie, edite, exclua ou restaure o banco pela página.

> **Nota:** esta UI é um front end de conveniência. Ela pode **não** expor todos os métodos disponíveis na API. Para a superfície completa (incluindo o que a UI omitir), use a **OPÇÃO 1** (`/docs`) ou a **OPÇÃO 2** (Postman).

---

## O que esta API faz

| Ação | Rota | Precisa de chave? |
|------|------|-------------------|
| Página inicial | `GET /` | Não |
| Listar carros | `GET /carros` | Não |
| Buscar carro | `GET /carros/{id}` | Não |
| Criar / editar / apagar | `POST` `PUT` `PATCH` `DELETE` `/carros...` | Sim |
| Restaurar banco | `POST /reset` | Sim |
| Documentação | `GET /docs` | Não |

Stack: **Go**, **SQLite**, documentação **OpenAPI / Swagger UI**, autenticação por header **`X-API-Key`**.
