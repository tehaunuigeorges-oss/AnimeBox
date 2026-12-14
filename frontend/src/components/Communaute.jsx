import { useEffect, useState } from "react";
import { getJSON } from "../api/client";
import "./Communaute.css";

function Communaute({ id, kind }) {
  const [data, setData] = useState(null);
  const [erreur, setErreur] = useState(false);

  useEffect(() => {
    setData(null);
    setErreur(false);
    getJSON(`${kind === "manga" ? "/manga" : "/anime"}/${id}/communaute`)
      .then(setData)
      .catch(() => setErreur(true));
  }, [id, kind]);

  if (erreur) return null;
  if (!data) return <section className="communaute"><p className="communaute-vide">Chargement…</p></section>;

  const max = Math.max(1, ...data.votes.map((v) => v.votes));

  return (
    <section className="communaute">
      <h2>Notes de la communauté</h2>
      <p className="communaute-total">
        {data.total.toLocaleString("fr-FR")} membres MyAnimeList
      </p>

      {data.votes.length > 0 && (
        <ol className="histogramme" aria-label="Répartition des notes">
          {data.votes.map((v) => (
            <li key={v.score} title={`${v.votes.toLocaleString("fr-FR")} votes (${v.percentage} %)`}>
              <span className="histogramme-barre" style={{ height: `${(v.votes / max) * 100}%` }} />
              <span className="histogramme-note">{v.score}</span>
            </li>
          ))}
        </ol>
      )}

      {data.reviews.length > 0 && (
        <ul className="avis-liste">
          {data.reviews.map((r) => (
            <li key={r.mal_id} className="avis">
              <header>
                <img src={r.user.images?.jpg?.image_url} alt="" width="32" height="32" />
                <strong>{r.user.username}</strong>
                <span className="avis-note">★ {r.score}/10</span>
              </header>
              <p>{r.review}</p>
              <a href={r.url} target="_blank" rel="noreferrer noopener">Lire sur MyAnimeList</a>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export default Communaute;
