const API_URL = import.meta.env.VITE_API_URL;


async function lire(res) {
  if (!res.ok) {
    throw new Error(res.status === 404 ? "introuvable" : "erreur serveur");
  }

  if (res.status === 204) {
    return null;
  }
  return res.json();
}


export async function getJSON(path) {
  const res = await fetch(API_URL + path);
  return lire(res);
}


export async function postJSON(path) {
  const res = await fetch(API_URL + path, { method: "POST" });
  return lire(res);
}

export async function putJSON(path, body) {
  const res = await fetch(API_URL + path, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  return lire(res);
}


export async function deleteJSON(path) {
  const res = await fetch(API_URL + path, { method: "DELETE" });
  return lire(res);
}
