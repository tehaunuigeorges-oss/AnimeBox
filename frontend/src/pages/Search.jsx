import { useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { getJSON } from "../api/client";
import PosterCard from "../components/PosterCard";
import "./Search.css";

function Search() {
  const [searchParams, setSearchParams] = useSearchParams();
  const q = searchParams.get("q") ?? "";
  const type = searchParams.get("type") ?? "anime";

  const [texte, setTexte] = useState(q);
  const [resultats, setResultats] = useState([]);
  const [easterEgg, setEasterEgg] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  useEffect(() => {
    setTexte(q);
  }, [q]);

  useEffect(() => {
    setEasterEgg(null);
    setError(null);

    if (!q) {
      setResultats([]);
      setLoading(false);
      return;
    }

    setLoading(true);
    const base = type === "manga" ? "/manga/recherche" : "/recherche";
    getJSON(`${base}?q=${encodeURIComponent(q)}`)
      .then((data) => {
        if (data.easterEgg) {
          setEasterEgg(data);
          setResultats([]);
        } else {
          setResultats(data.results ?? []);
        }
      })
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [q, type]);

  function lancer(e) {
    e.preventDefault();
    const recherche = texte.trim();
    if (recherche) {
      setSearchParams({ q: recherche, type });
    }
  }

  function changerType(nouveau) {
    const params = { type: nouveau };
    if (q) params.q = q;
    setSearchParams(params);
  }

  return (
    <div className="search">
      <h1 className="search-titre">Recherche</h1>

      <form className="search-form" onSubmit={lancer}>
        <input
          type="search"
          className="search-input"
          placeholder={
            type === "manga"
              ? "Titre ou auteur d'un manga…"
              : "Titre d'un animé…"
          }
          value={texte}
          onChange={(e) => setTexte(e.target.value)}
          aria-label="Rechercher"
        />
        <button type="submit" className="search-btn">
          Rechercher
        </button>
      </form>

      <div className="search-types">
        <button
          type="button"
          className={`search-type ${type === "anime" ? "actif" : ""}`}
          onClick={() => changerType("anime")}
        >
          Animés
        </button>
        <button
          type="button"
          className={`search-type ${type === "manga" ? "actif" : ""}`}
          onClick={() => changerType("manga")}
        >
          Mangas
        </button>
      </div>

      {loading && <p className="search-message">Recherche en cours…</p>}

      {error && <p className="search-message">Erreur : {error}</p>}

      {!loading && !error && easterEgg && (
        <div className="search-easter">
          {easterEgg.easterEgg === "undertaker" ? (
            <p>Bien joué, tu as trouvé un secret !</p>
          ) : (
            <>
              <p>Nos coups de cœur :</p>
              <div className="search-grid">
                {(easterEgg.picks ?? []).map((p) => (
                  <div key={p.anime.mal_id} className="search-pick">
                    <PosterCard anime={p.anime} />
                    <p>{p.word}</p>
                  </div>
                ))}
              </div>
            </>
          )}
        </div>
      )}

      {!loading && !error && !easterEgg && q && (
        <>
          <p className="search-message">
            {resultats.length > 0
              ? `${resultats.length} résultat${resultats.length > 1 ? "s" : ""} pour « ${q} »`
              : `Aucun résultat pour « ${q} »`}
          </p>
          <div className="search-grid">
            {resultats.map((item) => (
              <PosterCard key={item.mal_id} anime={item} />
            ))}
          </div>
        </>
      )}

      {!q && !loading && (
        <p className="search-message">
          Tape le titre d'un animé ou d'un manga pour commencer.
        </p>
      )}
    </div>
  );
}

export default Search;
