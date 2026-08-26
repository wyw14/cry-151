const endpoint = document.body.dataset.endpoint;
const target = document.querySelector("#records");
const statusLine = document.querySelector("#status");

function valueOf(value) {
  if (value === null || value === undefined || value === "") return "-";
  if (typeof value === "object") return JSON.stringify(value);
  return String(value);
}

function render(items) {
  target.replaceChildren();
  if (!Array.isArray(items) || items.length === 0) {
    const empty = document.createElement("div");
    empty.className = "empty";
    empty.textContent = "No active records";
    target.append(empty);
    return;
  }
  for (const item of items) {
    const card = document.createElement("article");
    card.className = "card";
    const title = document.createElement("h2");
    title.textContent = item.id || item.name || item.kind || "Record";
    card.append(title);
    const body = document.createElement("div");
    body.className = "kv";
    for (const [key, value] of Object.entries(item)) {
      if (key === "id") continue;
      const label = document.createElement("span");
      label.textContent = key.replaceAll("_", " ");
      const content = document.createElement("span");
      content.textContent = valueOf(value);
      body.append(label, content);
    }
    card.append(body);
    target.append(card);
  }
}

async function refresh() {
  statusLine.textContent = "Refreshing";
  try {
    const response = await fetch(endpoint, {headers: {Accept: "application/json"}});
    const payload = await response.json();
    if (!response.ok) throw new Error(payload.error || `HTTP ${response.status}`);
    render(payload.data);
    statusLine.textContent = `Updated ${new Date().toLocaleTimeString()}`;
  } catch (error) {
    statusLine.textContent = error.message;
    statusLine.className = "status danger";
  }
}

document.querySelector("#refresh").addEventListener("click", refresh);
refresh();
setInterval(refresh, 10000);
