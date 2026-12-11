const API_URL = import.meta.env.VITE_API_URL;

export async function getJSON(path) {
    const res = await fetch(API_URL + path);
    if(!res.ok) {
        throw new Error(res.status === 404 ? "introuvable" : "erreur serveur");
    }
    return res.json()
}