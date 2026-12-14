import { useEffect, useState } from "react";
import { getJSON, postJSON } from "../api/client";
import "./FavoriButton.css";

function FavoriButton({ id, kind }) {
  const [estFavori, setEstFavori] = useState(false);
  const [enCours, setEnCours] = useState(true); 
  const [erreur, setErreur] = useState(null);

  const kindApi = kind === "manga" ? "manga" : "";
  const prefixe = kind === "manga" ? "/manga/favoris" : "/favoris";

 
  useEffect(() => {
    setEnCours(true);
    setErreur(null);
    getJSON("/favoris")
      .then((liste) => {
        const trouve = (liste ?? []).some(
          (a) => a.mal_id === id && (a.kind ?? "") === kindApi
        );
        setEstFavori(trouve);
      })
      .catch(() => setErreur("Favoris indisponibles"))
      .finally(() => setEnCours(false));
  }, [id, kindApi]);

  function basculer() {
    setEnCours(true);
    setErreur(null);
    const path = estFavori ? `${prefixe}/${id}/supprimer` : `${prefixe}/${id}`;
    postJSON(path)
      .then(() => setEstFavori(!estFavori))
      .catch(() => setErreur("Impossible de modifier les favoris"))
      .finally(() => setEnCours(false));
  }

  return (
    <div className="favori">
      <button
        type="button"
        className={`favori-btn ${estFavori ? "actif" : ""}`}
        onClick={basculer}
        disabled={enCours}
        aria-pressed={estFavori}
      >
        <span className="favori-coeur" aria-hidden="true">
          {estFavori ? "♥" : "♡"}
        </span>
        {estFavori ? "Dans vos favoris" : "Ajouter aux favoris"}
      </button>
      {erreur && <p className="favori-erreur">{erreur}</p>}
    </div>
  );
}

export default FavoriButton;