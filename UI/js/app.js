(() => {
  const API_BASE = (window.APP_CONFIG && window.APP_CONFIG.apiBase) || "https://golang-d1-api-08.onrender.com";
  const DEFAULT_KEY = (window.APP_CONFIG && window.APP_CONFIG.defaultApiKey) || "123";
  const KEY_STORAGE = "api_carros_x_api_key";

  const els = {
    status: document.getElementById("status"),
    apiKey: document.getElementById("api-key"),
    toggleKey: document.getElementById("btn-toggle-key"),
    lista: document.getElementById("lista-carros"),
    tmpl: document.getElementById("tmpl-carros"),
    formFilter: document.getElementById("form-filter"),
    filtroMarca: document.getElementById("filtro-marca"),
    btnLimparFiltro: document.getElementById("btn-limpar-filtro"),
    btnRefresh: document.getElementById("btn-refresh"),
    formCarro: document.getElementById("form-carro"),
    formTitle: document.getElementById("form-title"),
    carroId: document.getElementById("carro-id"),
    marca: document.getElementById("marca"),
    modelo: document.getElementById("modelo"),
    ano: document.getElementById("ano"),
    btnSalvar: document.getElementById("btn-salvar"),
    btnCancelar: document.getElementById("btn-cancelar"),
    btnReset: document.getElementById("btn-reset"),
    apiLink: document.getElementById("api-link")
  };

  if (els.apiLink) {
    els.apiLink.href = `${API_BASE}/docs`;
  }

  function getApiKey() {
    return (els.apiKey.value || "").trim();
  }

  function saveApiKey() {
    localStorage.setItem(KEY_STORAGE, getApiKey());
  }

  function showStatus(message, type = "info") {
    const styles = {
      info: "border-sky-400/30 bg-sky-500/10 text-sky-100",
      ok: "border-emerald-400/30 bg-emerald-500/10 text-emerald-100",
      err: "border-red-400/30 bg-red-500/10 text-red-100"
    };
    els.status.className = `mb-6 rounded-2xl border px-4 py-3 text-sm ${styles[type] || styles.info}`;
    els.status.textContent = message;
    els.status.classList.remove("hidden");
  }

  function clearStatus() {
    els.status.classList.add("hidden");
    els.status.textContent = "";
  }

  async function apiFetch(path, options = {}) {
    const headers = Object.assign({}, options.headers || {});
    if (options.withKey) {
      headers["X-API-Key"] = getApiKey();
    }
    if (options.body && !headers["Content-Type"]) {
      headers["Content-Type"] = "application/json";
    }

    let response;
    try {
      response = await fetch(`${API_BASE}${path}`, {
        method: options.method || "GET",
        headers,
        body: options.body || undefined
      });
    } catch (err) {
      throw new Error(
        "Falha de rede/CORS ao falar com a API. Se a UI está no GitHub Pages, a API no Render precisa liberar CORS."
      );
    }

    const text = await response.text();
    let data = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch (_) {
        data = { raw: text };
      }
    }

    if (!response.ok) {
      const msg =
        (data && (data.erro || data.mensagem || data.raw)) ||
        `Erro HTTP ${response.status}`;
      const error = new Error(msg);
      error.status = response.status;
      throw error;
    }

    return data;
  }

  function renderLista(carros) {
    const html = Mustache.render(els.tmpl.innerHTML, { carros: carros || [] });
    els.lista.innerHTML = html;
  }

  async function carregarLista() {
    clearStatus();
    els.btnRefresh.disabled = true;
    els.btnRefresh.textContent = "Carregando…";
    try {
      const marca = (els.filtroMarca.value || "").trim();
      const qs = marca ? `?marca=${encodeURIComponent(marca)}` : "";
      const data = await apiFetch(`/carros${qs}`);
      renderLista(Array.isArray(data) ? data : []);
      showStatus(
        marca
          ? `Filtro aplicado: marca = "${marca}" (${(data || []).length} item(ns)).`
          : `Lista atualizada (${(data || []).length} carro(s)).`,
        "ok"
      );
    } catch (err) {
      renderLista([]);
      showStatus(err.message, "err");
    } finally {
      els.btnRefresh.disabled = false;
      els.btnRefresh.textContent = "Atualizar";
    }
  }

  function modoCriacao() {
    els.formTitle.textContent = "Novo carro";
    els.btnSalvar.textContent = "Criar";
    els.carroId.value = "";
    els.formCarro.reset();
    els.btnCancelar.classList.add("hidden");
  }

  function modoEdicao(carro) {
    els.formTitle.textContent = `Editar carro #${carro.id}`;
    els.btnSalvar.textContent = "Salvar (PUT)";
    els.carroId.value = String(carro.id);
    els.marca.value = carro.marca;
    els.modelo.value = carro.modelo;
    els.ano.value = String(carro.ano);
    els.btnCancelar.classList.remove("hidden");
    els.marca.focus();
  }

  els.apiKey.value = localStorage.getItem(KEY_STORAGE) || DEFAULT_KEY;

  els.apiKey.addEventListener("change", saveApiKey);
  els.apiKey.addEventListener("blur", saveApiKey);

  els.toggleKey.addEventListener("click", () => {
    const showing = els.apiKey.type === "text";
    els.apiKey.type = showing ? "password" : "text";
    els.toggleKey.textContent = showing ? "Ver" : "Ocultar";
  });

  els.btnRefresh.addEventListener("click", carregarLista);

  els.formFilter.addEventListener("submit", (e) => {
    e.preventDefault();
    carregarLista();
  });

  els.btnLimparFiltro.addEventListener("click", () => {
    els.filtroMarca.value = "";
    carregarLista();
  });

  els.formCarro.addEventListener("submit", async (e) => {
    e.preventDefault();
    saveApiKey();
    const payload = {
      marca: els.marca.value.trim(),
      modelo: els.modelo.value.trim(),
      ano: Number(els.ano.value)
    };
    const id = els.carroId.value.trim();

    try {
      if (id) {
        await apiFetch(`/carros/${id}`, {
          method: "PUT",
          withKey: true,
          body: JSON.stringify(payload)
        });
        showStatus(`Carro #${id} atualizado.`, "ok");
      } else {
        const created = await apiFetch("/carros", {
          method: "POST",
          withKey: true,
          body: JSON.stringify(payload)
        });
        showStatus(`Carro criado (id ${created && created.id ? created.id : "?"}).`, "ok");
      }
      modoCriacao();
      await carregarLista();
    } catch (err) {
      showStatus(err.message, "err");
    }
  });

  els.btnCancelar.addEventListener("click", modoCriacao);

  els.lista.addEventListener("click", async (e) => {
    const editBtn = e.target.closest(".btn-editar");
    const delBtn = e.target.closest(".btn-excluir");

    if (editBtn) {
      modoEdicao({
        id: Number(editBtn.dataset.id),
        marca: editBtn.dataset.marca,
        modelo: editBtn.dataset.modelo,
        ano: Number(editBtn.dataset.ano)
      });
      return;
    }

    if (delBtn) {
      const id = delBtn.dataset.id;
      if (!window.confirm(`Excluir o carro #${id}?`)) return;
      saveApiKey();
      try {
        await apiFetch(`/carros/${id}`, { method: "DELETE", withKey: true });
        showStatus(`Carro #${id} excluído.`, "ok");
        if (els.carroId.value === String(id)) modoCriacao();
        await carregarLista();
      } catch (err) {
        showStatus(err.message, "err");
      }
    }
  });

  els.btnReset.addEventListener("click", async () => {
    if (!window.confirm("Restaurar o banco no Render a partir do backup?")) return;
    saveApiKey();
    try {
      const data = await apiFetch("/reset", { method: "POST", withKey: true });
      showStatus((data && data.mensagem) || "Banco restaurado.", "ok");
      modoCriacao();
      await carregarLista();
    } catch (err) {
      showStatus(err.message, "err");
    }
  });

  // HTMX: se no futuro partials HTML forem usados, injeta a API key automaticamente.
  document.body.addEventListener("htmx:configRequest", (event) => {
    event.detail.headers["X-API-Key"] = getApiKey();
  });

  carregarLista();
})();
