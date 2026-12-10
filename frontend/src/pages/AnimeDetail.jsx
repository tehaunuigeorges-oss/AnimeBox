import { useParams } from "react-router-dom";
import { animes } from "../data/anime";
import { useState } from "react";
function AnimeDetail() {
  const { id } = useParams();
  const anime = animes.find((a) => a.id === Number(id));
  const [onglet, setOnglet] = useState("personnages");
  const onglets = [
    { id: "personnages", label: "Personnages" },
    { id: "staff", label: "Staff" },
    { id: "details", label: "Détails" },
    { id: "genres", label: "Genres" },
  ];
  return (
    <div>
      <h1> {anime.title} </h1>
      <h2>{anime.year}</h2>
      <h2>{anime.titleJapanese}</h2>
      <h2>{anime.titleJapanese}</h2>
      <h3>Réalisé par {anime.Producers}</h3>
      <p>{anime.synopsis}</p>
      <img>
        {" "}
        src={anime.poster} alt="${anime.title}"
      </img>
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
    </div>
  );
}
export default AnimeDetail;
