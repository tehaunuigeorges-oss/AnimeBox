import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { getJSON } from "../api/client";

const onglets = [
  { id: "personnages", label: "Personnages" },
  { id: "staff", label: "Staff" },
  { id: "details", label: "Détails" },
  { id: "genres", label: "Genres" },
];

function AnimeDetail() {
  const { id } = useParams();
  const [onglet, setOnglet] = useState("personnages");
  const [anime, setAnime] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    getJSON(`/anime/${id}`)
      .then(setAnime)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <p>Chargement…</p>;
  if (error === "introuvable") return <h1>Animé introuvable</h1>;
  if (error) return <p>Erreur : {error}</p>;

  return (
    <div>
      <img src={anime.images.jpg.large_image_url} alt={anime.title} />
      <h1>{anime.title}</h1>
      {anime.title_english && <h2>{anime.title_english}</h2>}
      {anime.year > 0 && <h2>{anime.year}</h2>}
      <h3>Studio : {anime.studios.map((s) => s.name).join(", ")}</h3>
      <p>{anime.synopsis}</p>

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
      {onglet === "staff" && <p>Le staff arrivera avec l'API.</p>}
      {onglet === "details" && (
        <ul>
          <li>Type : {anime.type}</li>
          <li>Épisodes : {anime.episodes > 0 ? anime.episodes : "En cours"}</li>
          <li>Statut : {anime.status}</li>
          <li>Note MAL : {anime.score}</li>
        </ul>
      )}
      {onglet === "genres" && (
        <div>
          {anime.genres.map((g) => (
            <span key={g.mal_id} className="tag">{g.name}</span>
          ))}
        </div>
      )}
    </div>
  );
}

export default AnimeDetail;