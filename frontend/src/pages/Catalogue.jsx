import { useEffect, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { getJSON } from "../api/client";
import PosterCard from "../components/PosterCard";
import "./Catalogue.css";


function Catalogue({ kind }) {
  const [searchParams, setSearchParams] = useSearchParams();
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [recherche, setRecherche] = useState("");
  const navigate = useNavigate();

  const estManga = kind === "manga";
  const nom = estManga ? "mangas" : "animés";


  const genre = searchParams.get("genre") ?? "";
  const type = searchParams.get("type") ?? "";
  const annee = searchParams.get("year") ?? "";
  const parPage = searchParams.get("per_page") ?? "";


  useEffect(() => {
    setLoading(true);
    setError(null);
    const route = estManga ? "/manga" : "/collection";
    getJSON(`${route}?${searchParams.toString()}`)
      .then(setData)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [estManga, searchParams]);


  function changer(cle, valeur) {
    const params = new URLSearchParams(searchParams);
    if (valeur) {
      params.set(cle, valeur);
    } else {
      params.delete(cle);
    }
    if (cle !== "page") {
      params.delete("page");
    }
    setSearchParams(params);
  }

  function allerPage(numero) {
    changer("page", String(numero));
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  function toutEffacer() {
    setSearchParams({});
  }

  function trouver(e) {
    e.preventDefault();
    const q = recherche.trim();
    if (q) {
      navigate(`/search?q=${encodeURIComponent(q)}&type=${kind}`);
    }
  }

 
  const actifs = [
    { cle: "genre", texte: genre },
    { cle: "type", texte: type },
    { cle: "year", texte: annee },
  ].filter((f) => f.texte);

  const page = data?.page;
  const annees = [...(data?.years ?? [])].reverse(); 

  return (
    <div className="catalogue">
      <h1 className="catalogue-titre">{estManga ? "Mangas" : "Animés"}</h1>

      {}
      <div className="catalogue-barre">
        <span className="catalogue-barre-label">Parcourir par</span>

        <div className="catalogue-filtres">
          <label className={`catalogue-filtre ${genre ? "actif" : ""}`}>
            <span className="sr-only">Genre</span>
            <select value={genre} onChange={(e) => changer("genre", e.target.value)}>
              <option value="">Genre</option>
              {(data?.genres ?? []).map((g) => (
                <option key={g} value={g}>
                  {g}
                </option>
              ))}
            </select>
          </label>

          <label className={`catalogue-filtre ${type ? "actif" : ""}`}>
            <span className="sr-only">Type</span>
            <select value={type} onChange={(e) => changer("type", e.target.value)}>
              <option value="">Type</option>
              {(data?.types ?? []).map((t) => (
                <option key={t} value={t}>
                  {t}
                </option>
              ))}
            </select>
          </label>

          <label className={`catalogue-filtre ${annee ? "actif" : ""}`}>
            <span className="sr-only">Année</span>
            <select value={annee} onChange={(e) => changer("year", e.target.value)}>
              <option value="">Année</option>
              {annees.map((a) => (
                <option key={a} value={a}>
                  {a}
                </option>
              ))}
            </select>
          </label>

          <label className="catalogue-filtre">
            <span className="sr-only">Résultats par page</span>
            <select value={parPage} onChange={(e) => changer("per_page", e.target.value)}>
              {(data?.sizes ?? [10, 20, 30]).map((s) => (
                <option key={s} value={s === 10 ? "" : s}>
                  {s} par page
                </option>
              ))}
            </select>
          </label>
        </div>

        <form className="catalogue-trouver" onSubmit={trouver}>
          <label htmlFor="trouver" className="catalogue-barre-label">
            Trouver un {estManga ? "manga" : "animé"}
          </label>
          <input
            id="trouver"
            type="search"
            value={recherche}
            onChange={(e) => setRecherche(e.target.value)}
          />
        </form>
      </div>

      {/* ---------- Les filtres actifs ---------- */}
      {actifs.length > 0 && (
        <div className="catalogue-actifs">
          {actifs.map((f) => (
            <button
              key={f.cle}
              type="button"
              className="catalogue-actif"
              onClick={() => changer(f.cle, "")}
              aria-label={`Retirer le filtre ${f.texte}`}
            >
              {f.texte} <span aria-hidden="true">✕</span>
            </button>
          ))}
          <button type="button" className="catalogue-effacer" onClick={toutEffacer}>
            Tout effacer
          </button>
        </div>
      )}

      <div className="catalogue-entete">
        <h2>{estManga ? "Top mangas" : "Top animés"}</h2>
        {page && !loading && (
          <span>
            Page {page.number} sur {page.total}
          </span>
        )}
      </div>

      {loading ? (
        <p className="catalogue-message">Chargement…</p>
      ) : error ? (
        <p className="catalogue-message">Erreur : {error}</p>
      ) : page.items.length === 0 ? (
        <div className="catalogue-message">
          <p>Aucun de ces {nom} ne correspond à ces filtres.</p>
          <button type="button" className="catalogue-effacer" onClick={toutEffacer}>
            Tout effacer
          </button>
        </div>
      ) : (
        <>
          <div className="catalogue-grid">
            {page.items.map((item) => (
              <PosterCard key={item.mal_id} anime={item} />
            ))}
          </div>

          {page.total > 1 && (
            <nav className="catalogue-pagination" aria-label="Pagination">
              <button
                type="button"
                disabled={page.number <= 1}
                onClick={() => allerPage(page.number - 1)}
              >
                ‹ Précédent
              </button>
              <span>
                Page {page.number} sur {page.total}
              </span>
              <button
                type="button"
                disabled={page.number >= page.total}
                onClick={() => allerPage(page.number + 1)}
              >
                Suivant ›
              </button>
            </nav>
          )}
        </>
      )}
    </div>
  );
}

export default Catalogue;