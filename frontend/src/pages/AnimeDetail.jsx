import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { getJSON } from "../api/client";
import FavoriButton from "../components/FavoriButton";
import StarRating from "../components/StarRating";
import Communaute from "../components/Communaute";
import "./AnimeDetail.css";

const onglets = [
  { id: "personnages", label: "Personnages" },
  { id: "staff", label: "Staff" },
  { id: "details", label: "Détails" },
  { id: "genres", label: "Genres" },
];

const saisons = {
  winter: "Hiver",
  spring: "Printemps",
  summer: "Été",
  fall: "Automne",
};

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

function AnimeDetail() {
  const { id } = useParams();
  const [onglet, setOnglet] = useState("details");
  const [anime, setAnime] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [trailerVisible, setTrailerVisible] = useState(false);

  useEffect(() => {
    setLoading(true);
    setError(null);
    setTrailerVisible(false);
    getJSON(`/anime/${id}`)
      .then(setAnime)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <p className="detail-message">Chargement…</p>;
  if (error === "introuvable")
    return <p className="detail-message">Animé introuvable</p>;
  if (error) return <p className="detail-message">Erreur : {error}</p>;

  const poster = anime.images.jpg.large_image_url;

  const annee =
    anime.year > 0
      ? anime.year
      : anime.aired?.from
        ? new Date(anime.aired.from).getFullYear()
        : null;

  const studios = noms(anime.studios);

  let episodes = null;
  if (anime.episodes > 0) {
    episodes = `${anime.episodes} épisode${anime.episodes > 1 ? "s" : ""}`;
  } else if (anime.airing) {
    episodes = "En cours";
  }

  const meta = [annee, anime.type, episodes, anime.duration].filter(Boolean);

  const saison = anime.season
    ? `${saisons[anime.season]} ${annee ?? ""}`.trim()
    : null;

  const details = [
    { label: "Studio", valeurs: studios },
    { label: "Producteurs", valeurs: noms(anime.producers) },
    { label: "Licences", valeurs: noms(anime.licensors) },
    { label: "Source", valeurs: [anime.source] },
    { label: "Statut", valeurs: [anime.status] },
    { label: "Diffusion", valeurs: [anime.aired?.string] },
    { label: "Saison", valeurs: [saison] },
    { label: "Durée", valeurs: [anime.duration] },
    { label: "Classification", valeurs: [anime.rating] },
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
      {/* L'affiche agrandie et floutée sert d'image de fond */}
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

          {studios.length > 0 && (
            <p className="detail-studio">
              Studio <strong>{studios.join(", ")}</strong>
            </p>
          )}

          {anime.score > 0 && (
            <p className="detail-score">
              ★ {anime.score.toLocaleString("fr-FR")}{" "}
              <span>sur MyAnimeList</span>
            </p>
          )}

          <FavoriButton id={anime.mal_id} kind="anime" />
          <StarRating id={anime.mal_id} kind="anime" />

          {anime.synopsis && (
            <p className="detail-synopsis">{anime.synopsis}</p>
          )}

          {anime.trailer?.embed_url &&
            (trailerVisible ? (
              <div className="detail-trailer">
                <iframe
                  src={anime.trailer.embed_url}
                  title={`Bande-annonce de ${anime.title}`}
                  allow="autoplay; encrypted-media; picture-in-picture"
                  allowFullScreen
                />
              </div>
            ) : (
              <button
                type="button"
                className="detail-trailer-btn"
                onClick={() => setTrailerVisible(true)}
              >
                ▶ Voir la bande-annonce
              </button>
            ))}

          {/* Les onglets */}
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
                Les personnages arriveront quand la route /anime/{id}/characters
                existera côté back-end.
              </p>
            )}

            {onglet === "staff" && (
              <p className="onglet-vide">
                Le staff arrivera quand la route /anime/{id}/staff existera côté
                back-end.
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
      <Communaute id={anime.mal_id} kind="anime" />
    </div>
  );
}

export default AnimeDetail;
