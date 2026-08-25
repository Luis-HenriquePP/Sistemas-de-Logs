const logsBody = document.getElementById("logs");
const form = document.getElementById("logForm");
const search = document.getElementById("search");
const statusText = document.getElementById("status");

const siteForm = document.getElementById("siteForm");
const siteSelect = document.getElementById("siteSelect");

let logs = [];
let sites = [];


async function loadSites() {
    try {
        const response = await fetch("/sites");

        if (!response.ok) {
            throw new Error();
        }

        sites = await response.json();

        siteSelect.innerHTML = `
            <option value="">
                Todos os sites
            </option>
        `;

        sites.forEach(site => {
            const option = document.createElement("option");

            option.value = site.id;
            option.textContent = site.name;

            siteSelect.appendChild(option);
        });

    } catch (error) {
        console.error("Erro ao carregar sites:", error);
    }
}



siteForm.addEventListener("submit", async event => {
    event.preventDefault();

    const payload = {
        name: document.getElementById("site-name").value.trim(),
        url: document.getElementById("site-url").value.trim()
    };

    try {

        const response = await fetch("/sites/create", {
            method: "POST",

            headers: {
                "Content-Type": "application/json"
            },

            body: JSON.stringify(payload)
        });

        if (!response.ok) {
            const message = await response.text();

            alert(message || "Não foi possível cadastrar o site.");

            return;
        }

        alert("Site cadastrado com sucesso!");

        siteForm.reset();

        await loadSites();
        await loadLogs();

    } catch (error) {
        alert("Erro ao conectar com o servidor.");
    }
});


async function loadLogs() {

    statusText.textContent = "Carregando...";

    try {

        const response = await fetch("/logs");

        if (!response.ok) {
            throw new Error();
        }

        logs = await response.json();

        render();

        statusText.textContent =
            `${logs.length} log(s) encontrado(s)`;

    } catch (error) {

        statusText.textContent =
            "Não foi possível carregar os logs.";
    }
}


function render() {

    const query = search.value.toLowerCase();

    const selectedSite = siteSelect.value;


    let filtered = logs.filter(log => {

        const matchesSearch =
            `${log.level} ${log.service} ${log.message}`
                .toLowerCase()
                .includes(query);


        const matchesSite =
            !selectedSite ||
            String(log.site_id) === String(selectedSite);


        return matchesSearch && matchesSite;

    });

    document.getElementById("total").textContent =
        filtered.length;

    document.getElementById("info").textContent =
        filtered.filter(log => log.level === "INFO").length;

    document.getElementById("warn").textContent =
        filtered.filter(log => log.level === "WARN").length;

    document.getElementById("error").textContent =
        filtered.filter(log => log.level === "ERROR").length;



    if (!filtered.length) {

        logsBody.innerHTML = `
            <tr>
                <td colspan="6" class="empty">
                    Nenhum log encontrado.
                </td>
            </tr>
        `;

        return;
    }


    logsBody.innerHTML = filtered
        .map(log => `
            <tr>

                <td>
                    ${log.id}
                </td>

                <td>
                    <span class="badge">
                        ${escapeHTML(log.level)}
                    </span>
                </td>

                <td>
                    ${escapeHTML(log.service)}
                </td>

                <td>
                    ${escapeHTML(log.message)}
                </td>

                <td>
                    ${new Date(
                        log.timestamp
                    ).toLocaleString("pt-BR")}
                </td>

                <td>
                    <button
                        class="delete"
                        onclick="deleteLog(${log.id})"
                    >
                        Excluir
                    </button>
                </td>

            </tr>
        `)
        .join("");
}



async function deleteLog(id) {

    if (!confirm(`Excluir o log #${id}?`)) {
        return;
    }


    const response = await fetch(
        `/logs/${id}`,
        {
            method: "DELETE"
        }
    );


    if (!response.ok) {

        alert(
            "Não foi possível excluir o log."
        );

        return;
    }


    await loadLogs();
}



function escapeHTML(value) {

    return String(value)
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;")
        .replaceAll('"', "&quot;")
        .replaceAll("'", "&#039;");
}



document
    .getElementById("refreshButton")
    .addEventListener(
        "click",
        async () => {

            await loadSites();
            await loadLogs();

        }
    );



search.addEventListener(
    "input",
    render
);


siteSelect.addEventListener(
    "change",
    render
);



loadSites();
loadLogs();

const resetButton = document.getElementById("resetButton");
resetButton.addEventListener("click", async () => {
    const confirmed = confirm(
        "ATENÇÃO!\n\nIsso irá apagar TODOS os sites e TODOS os logs.\n\nDeseja continuar?"
    );

    if (!confirmed) {
        return;
    }

    try {
        const response = await fetch("/database/reset", {
            method: "DELETE"
        });

        if (!response.ok) {
            alert("Não foi possível zerar o banco.");
            return;
        }

        alert("Banco zerado com sucesso!");

        await loadSites();
        await loadLogs();

    } catch (error) {
        alert("Erro ao conectar com o servidor.");
    }
});