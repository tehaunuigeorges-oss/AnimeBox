import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { getJSON } from "../api/client";

const onglets = [
  { id: "personnages", label: "Personnages" },
  { id: "details", label: "Détails" },
  { id: "genres", label: "Genres" },
];


function noms(liste) {
  return (liste ?? []).map((x) => x.name).join(", ");
}

function MangaDetail() {
  const { id } = useParams();
  const [onglet, setOnglet] = useState("personnages");
  const [manga, setManga] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    getJSON(`/manga/${id}`)
      .then(setManga)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <p>Chargement…</p>;
  if (error === "introuvable") return <h1>Manga introuvable</h1>;
  if (error) return <p>Erreur : {error}</p>;

  return (
    <div>
      <img src={manga.images.jpg.large_image_url} alt={manga.title} />
      <h1>{manga.title}</h1>
      {manga.title_english && <h2>{manga.title_english}</h2>}
      {manga.year > 0 && <h2>{manga.year}</h2>}
      {manga.authors?.length > 0 && <h3>Auteur : {noms(manga.authors)}</h3>}
      <p>{manga.synopsis}</p>

      {onglets.map((o) => (
        <button
          key={o.id}
          type="button"
          className={`button-onglet ${onglet === o.id ? "actif" : ""}`}
          onClick={() => setOnglet(o.id)}
        >
          {o.label}
        </button>
      ))}

      {onglet === "personnages" && <p>Les personnages arriveront avec l'API.</p>}

      {onglet === "details" && (
        <ul>
          <li>Type : {manga.type}</li>
          <li>Chapitres : {manga.chapters > 0 ? manga.chapters : "En cours"}</li>
          <li>Volumes : {manga.volumes > 0 ? manga.volumes : "En cours"}</li>
          <li>Statut : {manga.status}</li>
          {manga.published?.string && <li>Publication : {manga.published.string}</li>}
          {manga.serializations?.length > 0 && (
            <li>Magazine : {noms(manga.serializations)}</li>
          )}
          <li>Note MAL : {manga.score}</li>
        </ul>
      )}

      {onglet === "genres" && (
        <div>
          {[...(manga.genres ?? []), ...(manga.themes ?? []), ...(manga.demographics ?? [])].map((g) => (
            <span key={g.mal_id} className="tag">{g.name}</span>
          ))}
        </div>
      )}
    </div>
  );
}

export default MangaDetail;