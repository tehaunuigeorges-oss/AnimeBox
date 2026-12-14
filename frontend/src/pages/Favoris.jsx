import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { getJSON, postJSON } from "../api/client";
import PosterCard from "../components/PosterCard";
import "./Favoris.css";

const ONGLETS = [
  { valeur: "tous", label: "Tous" },
  { valeur: "anime", label: "Animés" },
  { valeur: "manga", label: "Mangas" },
];

function Favoris() {
  const [params, setParams] = useSearchParams();
  const onglet = params.get("type") ?? "tous";

  const [favoris, setFavoris] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    getJSON("/favoris")
      .then((liste) => setFavoris(liste ?? []))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  function estManga(item) {
    return item.kind === "manga";
  }

  function retirer(item) {
    const prefixe = estManga(item) ? "/manga/favoris" : "/favoris";
    postJSON(`${prefixe}/${item.mal_id}/supprimer`)
      .then(() =>
        setFavoris((liste) =>
          liste.filter(
            (f) => !(f.mal_id === item.mal_id && estManga(f) === estManga(item))
          )
        )
      )
      .catch(() => setError("Impossible de retirer ce favori."));
  }

  function changerOnglet(valeur) {
    if (valeur === "tous") {
      setParams({});
    } else {
      setParams({ type: valeur });
    }
  }

  const nbAnimes = favoris.filter((f) => !estManga(f)).length;
  const nbMangas = favoris.length - nbAnimes;
  const compteurs = { tous: favoris.length, anime: nbAnimes, manga: nbMangas };

  const affiches = favoris.filter((f) => {
    if (onglet === "anime") return !estManga(f);
    if (onglet === "manga") return estManga(f);
    return true;
  });

  return (
    <main className="favoris">
      <h1 className="favoris-titre">Mes favoris</h1>

      <div className="favoris-onglets" role="tablist">
        {ONGLETS.map((o) => (
          <button
            key={o.valeur}
            type="button"
            role="tab"
            aria-selected={onglet === o.valeur}
            className={`favoris-onglet ${onglet === o.valeur ? "actif" : ""}`}
            onClick={() => changerOnglet(o.valeur)}
          >
            {o.label}
            <span className="favoris-compteur">{compteurs[o.valeur]}</span>
          </button>
        ))}
      </div>

      {loading ? (
        <p className="favoris-message">Chargement…</p>
      ) : error ? (
        <p className="favoris-message favoris-erreur">{error}</p>
      ) : affiches.length === 0 ? (
        <div className="favoris-vide">
          <span className="favoris-vide-coeur" aria-hidden="true">♡</span>
          <p>
            {onglet === "manga"
              ? "Aucun manga en favori pour l'instant."
              : onglet === "anime"
              ? "Aucun animé en favori pour l'instant."
              : "Tu n'as encore aucun favori."}
          </p>
          <div className="favoris-vide-liens">
            <Link to="/collection" className="favoris-lien">Parcourir les animés</Link>
            <Link to="/mangas" className="favoris-lien">Parcourir les mangas</Link>
          </div>
        </div>
      ) : (
        <div className="favoris-grille">
          {affiches.map((item) => (
            <div key={`${item.kind ?? "anime"}-${item.mal_id}`} className="favoris-carte">
              <PosterCard anime={item} />
              <button
                type="button"
                className="favoris-retirer"
                onClick={() => retirer(item)}
                aria-label={`Retirer ${item.title} des favoris`}
                title="Retirer des favoris"
              >
                ✕
              </button>
            </div>
          ))}
        </div>
      )}
    </main>
  );
}

export default Favoris;