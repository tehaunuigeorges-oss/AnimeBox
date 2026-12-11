import { useParams } from "react-router-dom";
import { animes } from "../data/anime";
import { useState } from "react";

const onglets = [
  { id: "personnages", label: "Personnages" },
  { id: "staff", label: "Staff" },
  { id: "details", label: "Détails" },
  { id: "genres", label: "Genres" },
];

function AnimeDetail() {
  const { id } = useParams();
  const anime = animes.find((a) => a.id === Number(id));
  const [onglet, setOnglet] = useState("personnages");

  if (!anime) {
    return <h1>Animé introuvable</h1>;
  }
  return (
    <div>
      <img src={anime.images.jpg.large_image_url} alt={anime.title}/>
      <h1> {anime.title} </h1>
      <h2>{anime.year}</h2>
      <h2>{anime.titleJapanese}</h2>
       <h3>Studio : {anime.studios.join(", ")}</h3>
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
          <li>Épisodes : {anime.episodes ?? "En cours"}</li>
          <li>Statut : {anime.status}</li>
          <li>Saison : {anime.season} {anime.year}</li>
        </ul>
      )}

      {onglet === "genres" && (
        <div>
          {anime.genres.map((g) => (
            <span key={g} className="tag">{g}</span>
          ))}
        </div>
      )}
    </div>
    
  );
}
export default AnimeDetail;
