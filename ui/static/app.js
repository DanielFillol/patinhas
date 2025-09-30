/* Admin UI genérico para os recursos do /api/* */

const state = {
    resource: null,
    resources: [],
    page: 1,
    size: 20,
    sort: "created_at desc",
    q: "",
    rows: [],
    selected: null,
};

// ---------- helpers ----------
const $ = (s) => document.querySelector(s);
const $$ = (s) => document.querySelectorAll(s);
const sleep = (ms) => new Promise(r => setTimeout(r, ms));

function toast(msg, ok = true) {
    console.log(msg);
    const el = document.createElement("div");
    el.className = `fixed bottom-4 right-4 px-3 py-2 rounded-xl text-sm shadow-md ${ok ? "bg-emerald-600 text-white" : "bg-rose-600 text-white"}`;
    el.textContent = msg;
    document.body.appendChild(el);
    setTimeout(() => el.remove(), 2400);
}

function sanitizeForCreate(obj) {
    if (!obj || typeof obj !== "object") return obj;
    const remove = new Set(["id","created_at","updated_at","deleted_at"]);
    const out = {};
    Object.keys(obj).forEach(k => {
        if (!remove.has(k)) out[k] = obj[k];
    });
    return out;
}

function fmt(v) {
    if (v === null || v === undefined) return "";
    if (typeof v === "object") return JSON.stringify(v);
    return String(v);
}

function guessColumns(rows) {
    if (!rows || rows.length === 0) return ["id","created_at","updated_at"];
    const keys = new Set();
    rows.slice(0, 10).forEach(r => Object.keys(r).forEach(k => keys.add(k)));
    // Id e metadados primeiro
    const head = ["id","status","Name","name","description","document","billing_period","reason","notes","invoice_number","payment_status","created_at","updated_at"];
    const rest = [...keys].filter(k => !head.includes(k) && !k.endsWith("_json"));
    return [...head.filter(k => keys.has(k)), ...rest].slice(0, 10);
}

// ---------- API ----------
async function list(resource) {
    const url = new URL(`/api/${resource}`, location.origin);
    url.searchParams.set("page", state.page);
    url.searchParams.set("size", state.size);
    if (state.q) url.searchParams.set("q", state.q);
    if (state.sort) url.searchParams.set("sort", state.sort);
    const res = await fetch(url);
    if (!res.ok) throw new Error(`GET ${url} => ${res.status}`);
    return res.json();
}
async function get(resource, id) {
    const res = await fetch(`/api/${resource}/${id}`);
    if (!res.ok) throw new Error(`GET detail => ${res.status}`);
    return res.json();
}
async function create(resource, obj) {
    const res = await fetch(`/api/${resource}`, {
        method: "POST",
        headers: {"Content-Type":"application/json"},
        body: JSON.stringify(sanitizeForCreate(obj)),
    });
    const body = await res.text();
    if (!res.ok) throw new Error(`POST => ${res.status}: ${body}`);
    return JSON.parse(body);
}
async function update(resource, id, obj) {
    const res = await fetch(`/api/${resource}/${id}`, {
        method: "PUT",
        headers: {"Content-Type":"application/json"},
        body: JSON.stringify(obj),
    });
    const body = await res.text();
    if (!res.ok) throw new Error(`PUT => ${res.status}: ${body}`);
    return JSON.parse(body);
}
async function remove(resource, id) {
    const res = await fetch(`/api/${resource}/${id}`, { method: "DELETE" });
    if (res.status === 204) return true;
    const body = await res.text();
    throw new Error(`DELETE => ${res.status}: ${body}`);
}
async function restore(resource, id) {
    const res = await fetch(`/api/${resource}/${id}/restore`, { method: "POST" });
    if (!res.ok) {
        const body = await res.text();
        throw new Error(`RESTORE => ${res.status}: ${body}`);
    }
    return res.json();
}

// ---------- UI render ----------
function renderSidebar(resources) {
    const box = $("#resource-list");
    box.innerHTML = "";
    resources.forEach(r => {
        const btn = document.createElement("button");
        btn.className = "w-full text-left px-3 py-2 rounded-lg hover:bg-slate-100 transition";
        btn.innerHTML = `<span class="mono text-xs text-slate-500">/${r.Path}</span><br><span class="text-sm font-medium">${r.Name.replace(/^models\./,"")}</span>`;
        btn.onclick = () => selectResource(r);
        box.appendChild(btn);
    });
}

function renderTable(rows) {
    const cols = guessColumns(rows);
    const th = cols.map(c => `<th class="text-left px-3 py-2 text-xs uppercase tracking-wider text-slate-500">${c}</th>`).join("") + `<th class="px-3 py-2"></th>`;
    $("#thead").innerHTML = `<tr>${th}</tr>`;

    const body = rows.map(r => {
        const tds = cols.map(k => `<td class="px-3 py-2 border-t border-slate-100 align-top">${fmt(r[k])}</td>`).join("");
        return `<tr class="hover:bg-slate-50">
      ${tds}
      <td class="px-3 py-2 border-t border-slate-100 text-right">
        <button class="btn-outline text-xs" data-action="detail" data-id="${r.id}">Detalhes</button>
      </td>
    </tr>`;
    }).join("");

    $("#tbody").innerHTML = body || `<tr><td class="px-3 py-6 text-center text-slate-500" colspan="${cols.length+1}">Sem resultados</td></tr>`;

    // bind detail buttons
    $$("#tbody [data-action='detail']").forEach(b => {
        b.addEventListener("click", async (e) => {
            const id = e.currentTarget.dataset.id;
            const obj = await get(state.resource.Path, id);
            openDrawer(obj);
        });
    });

    $("#itemCount").textContent = rows.length;
}

function setTitle(r) {
    $("#title").textContent = `/${r.Path}`;
    $("#title-badge").classList.remove("hidden");
    $("#title-badge").textContent = r.Name.replace(/^models\./,"");
}

async function selectResource(r) {
    state.resource = r;
    state.page = 1;
    setTitle(r);
    $("#btn-new").disabled = false;
    await reload();
}

async function reload() {
    const rows = await list(state.resource.Path);
    state.rows = rows;
    renderTable(rows);
    $("#pageNum").textContent = String(state.page);
}

function openDrawer(obj) {
    state.selected = obj;
    $("#drawer-title").textContent = `/${state.resource.Path} • ${obj.id ? obj.id : "Novo"}`;
    $("#editor").value = JSON.stringify(obj, null, 2);
    $("#editor-hint").textContent = "Dica: edite e clique em Salvar. Para excluir, use Excluir; para desfazer soft-delete, use Restaurar.";
    $("#drawer").classList.remove("hidden");
}
function closeDrawer() {
    $("#drawer").classList.add("hidden");
    state.selected = null;
}

// ---------- eventos ----------
async function boot() {
    // catálogo
    const res = await fetch("/api/_resources");
    state.resources = await res.json();
    renderSidebar(state.resources);

    // binds
    $("#btn-reload").onclick = reload;
    $("#prev").onclick = async () => { if (state.page>1){ state.page--; await reload(); } };
    $("#next").onclick = async () => { state.page++; await reload(); };

    $("#pageSize").onchange = async (e) => { state.size = Number(e.target.value); state.page=1; await reload(); };
    $("#sort").onchange = async (e) => { state.sort = e.target.value; state.page=1; await reload(); };
    $("#search").oninput = async (e) => { state.q = e.target.value.trim(); state.page=1; await reload(); };

    $("#btn-new").onclick = () => {
        $("#modal").classList.remove("hidden");
        $("#create-json").value = "";
        $("#modal-hint").textContent = "";
    };
    $("#modal-close").onclick = () => $("#modal").classList.add("hidden");
    $("#btn-create-template").onclick = () => {
        // tenta gerar template a partir das colunas detectadas nos itens atuais
        const sampleCols = guessColumns(state.rows);
        const t = {};
        sampleCols.forEach(k => {
            if (["id","created_at","updated_at","deleted_at"].includes(k)) return;
            t[k] = "";
        });
        $("#create-json").value = JSON.stringify(t, null, 2);
    };
    $("#btn-create").onclick = async () => {
        try {
            const obj = JSON.parse($("#create-json").value || "{}");
            const created = await create(state.resource.Path, obj);
            $("#modal-hint").textContent = `Criado: ${created.id || "(sem id na resposta)"}`;
            toast("Criado com sucesso");
            $("#modal").classList.add("hidden");
            await reload();
            openDrawer(created);
        } catch (err) {
            $("#modal-hint").textContent = String(err);
            toast("Erro ao criar", false);
        }
    };

    $("#btn-drawer-close").onclick = closeDrawer;
    $("#btn-save").onclick = async () => {
        try {
            const obj = JSON.parse($("#editor").value);
            const id = obj.id;
            if (!id) { toast("Objeto sem id para PUT", false); return; }
            const up = await update(state.resource.Path, id, obj);
            toast("Salvo");
            await reload();
            openDrawer(up);
        } catch (err) {
            toast(String(err), false);
        }
    };
    $("#btn-delete").onclick = async () => {
        try {
            const obj = JSON.parse($("#editor").value);
            if (!obj.id) { toast("Sem id", false); return; }
            if (!confirm("Confirmar exclusão (soft delete)?")) return;
            await remove(state.resource.Path, obj.id);
            toast("Excluído");
            closeDrawer();
            await reload();
        } catch (err) {
            toast(String(err), false);
        }
    };
    $("#btn-restore").onclick = async () => {
        try {
            const obj = JSON.parse($("#editor").value);
            if (!obj.id) { toast("Sem id", false); return; }
            const restored = await restore(state.resource.Path, obj.id);
            toast("Restaurado");
            await reload();
            openDrawer(restored);
        } catch (err) {
            toast(String(err), false);
        }
    };

    // atalhos
    document.addEventListener("keydown", (e) => {
        if (e.key === "/" && document.activeElement.tagName !== "INPUT" && document.activeElement.tagName !== "TEXTAREA") {
            e.preventDefault();
            $("#search").focus();
        }
        if (e.key.toLowerCase() === "r" && !$("#modal").classList.contains("hidden")) return;
        if (e.key.toLowerCase() === "r" && document.activeElement.tagName !== "INPUT" && document.activeElement.tagName !== "TEXTAREA") {
            e.preventDefault();
            $("#btn-reload").click();
        }
        if (e.key.toLowerCase() === "n" && !state?.resource?.Path) return;
        if (e.key.toLowerCase() === "n" && document.activeElement.tagName !== "INPUT" && document.activeElement.tagName !== "TEXTAREA") {
            e.preventDefault();
            $("#btn-new").click();
        }
        if (e.key === "Escape") {
            $("#modal").classList.add("hidden");
            if (!$("#drawer").classList.contains("hidden")) closeDrawer();
        }
    });

    // tenta selecionar automaticamente o primeiro recurso
    if (state.resources.length) selectResource(state.resources[0]);
}

// inicializa
boot().catch(err => {
    toast("Falha ao carregar recursos: " + err, false);
});
