import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { getJSON } from "../api/client";
import FavoriButton from "../components/FavoriButton";
import StarRating from "../components/StarRating";
import Communaute from "../components/Communaute";
import "./AnimeDetail.css";

const onglets = [
  { id: "personnages", label: "Personnages" },
  { id: "details", label: "Détails" },
  { id: "genres", label: "Genres" },
];

function noms(liste) {
  return (liste ?? []).map((x) => x.name);
}

function Tags({ valeurs }) {
  return (
    <div className="tags">
      {valeurs.map((v, i) => (
        <span key={`${v}-${i}`} className="tag">
          {v}
        </span>
      ))}
    </div>
  );
}

function LigneDetail({ label, children }) {
  return (
    <div className="detail-ligne">
      <span className="detail-label">{label}</span>
      <div className="detail-valeur">{children}</div>
    </div>
  );
}

function MangaDetail() {
  const { id } = useParams();
  const [onglet, setOnglet] = useState("details");
  const [anime, setAnime] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    setLoading(true);
    setError(null);
    getJSON(`/manga/${id}`)
      .then(setAnime)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <p className="detail-message">Chargement…</p>;
  if (error === "introuvable")
    return <p className="detail-message">Manga introuvable</p>;
  if (error) return <p className="detail-message">Erreur : {error}</p>;

  const poster = anime.images.jpg.large_image_url;

  const annee = anime.year > 0 ? anime.year : null;

  const auteurs = noms(anime.authors);

  const chapitres = anime.chapters > 0 ? `${anime.chapters} chapitres` : null;
  const volumes = anime.volumes > 0 ? `${anime.volumes} volumes` : null;
  const enCours = anime.status === "Publishing" ? "En cours" : null;

  const meta = [annee, anime.type, chapitres ?? enCours, volumes].filter(
    Boolean,
  );

  const details = [
    { label: "Auteurs", valeurs: auteurs },
    { label: "Magazine", valeurs: noms(anime.serializations) },
    { label: "Statut", valeurs: [anime.status] },
    { label: "Publication", valeurs: [anime.published?.string] },
    {
      label: "Chapitres",
      valeurs: [anime.chapters > 0 ? String(anime.chapters) : null],
    },
    {
      label: "Volumes",
      valeurs: [anime.volumes > 0 ? String(anime.volumes) : null],
    },
  ]
    .map((d) => ({ ...d, valeurs: d.valeurs.filter(Boolean) }))
    .filter((d) => d.valeurs.length > 0);

  const titresAlternatifs = [
    anime.title_english,
    anime.title_japanese,
    ...(anime.title_synonyms ?? []),
  ].filter((t) => t && t !== anime.title);

  const genres = [
    { label: "Genres", valeurs: noms(anime.genres) },
    { label: "Thèmes", valeurs: noms(anime.themes) },
    { label: "Démographie", valeurs: noms(anime.demographics) },
    { label: "Contenu adulte", valeurs: noms(anime.explicit_genres) },
  ].filter((g) => g.valeurs.length > 0);

  return (
    <div className="detail-page">
      <div
        className="detail-backdrop"
        style={{ backgroundImage: `url(${poster})` }}
        aria-hidden="true"
      />

      <div className="detail">
        <img className="detail-poster" src={poster} alt={anime.title} />

        <div className="detail-infos">
          <h1 className="detail-titre">{anime.title}</h1>
          {anime.title_japanese && (
            <p className="detail-titre-jp">{anime.title_japanese}</p>
          )}

          {meta.length > 0 && <p className="detail-meta">{meta.join(" · ")}</p>}

          {auteurs.length > 0 && (
            <p className="detail-studio">
              Par <strong>{auteurs.join(", ")}</strong>
            </p>
          )}

          {anime.score > 0 && (
            <p className="detail-score">
              ★ {anime.score.toLocaleString("fr-FR")}{" "}
              <span>sur MyAnimeList</span>
            </p>
          )}

          <FavoriButton id={anime.mal_id} kind="manga" />
          <StarRating id={anime.mal_id} kind="manga" />

          {anime.synopsis && (
            <p className="detail-synopsis">{anime.synopsis}</p>
          )}

          <div className="onglets" role="tablist">
            {onglets.map((o) => (
              <button
                key={o.id}
                type="button"
                role="tab"
                aria-selected={onglet === o.id}
                className={`onglet ${onglet === o.id ? "actif" : ""}`}
                onClick={() => setOnglet(o.id)}
              >
                {o.label}
              </button>
            ))}
          </div>

          <div className="onglet-contenu">
            {onglet === "personnages" && (
              <p className="onglet-vide">
                Les personnages arriveront quand la route /manga/{id}/characters
                existera côté back-end.
              </p>
            )}

            {onglet === "details" && (
              <>
                {details.map((d) => (
                  <LigneDetail key={d.label} label={d.label}>
                    <Tags valeurs={d.valeurs} />
                  </LigneDetail>
                ))}
                {titresAlternatifs.length > 0 && (
                  <LigneDetail label="Titres alternatifs">
                    <p className="detail-texte">
                      {titresAlternatifs.join(", ")}
                    </p>
                  </LigneDetail>
                )}
              </>
            )}

            {onglet === "genres" &&
              (genres.length > 0 ? (
                genres.map((g) => (
                  <LigneDetail key={g.label} label={g.label}>
                    <Tags valeurs={g.valeurs} />
                  </LigneDetail>
                ))
              ) : (
                <p className="onglet-vide">Aucun genre renseigné.</p>
              ))}
          </div>
        </div>
      </div>
      <Communaute id={anime.mal_id} kind="manga" />
    </div>
  );
}

export default MangaDetail;
