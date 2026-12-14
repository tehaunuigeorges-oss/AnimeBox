import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { getJSON } from "../api/client";
import "./MesNotes.css";

function etoiles(note) {
  return "★".repeat(Math.floor(note)) + (note % 1 ? "½" : "");
}

function MesNotes() {
  const [notes, setNotes] = useState(null);
  const [erreur, setErreur] = useState(null);

  useEffect(() => {
    getJSON("/notes")
      .then(setNotes)
      .catch(() => setErreur("Notes indisponibles"));
  }, []);

  if (erreur) return <p className="favori-erreur">{erreur}</p>;
  if (!notes) return <p className="notes-vide">Chargement…</p>;

  const moyenne = notes.length
    ? (notes.reduce((somme, n) => somme + n.rating, 0) / notes.length).toFixed(1)
    : null;

  const tri = [...notes].sort((a, b) => b.updated_at.localeCompare(a.updated_at));

  return (
    <main className="mes-notes">
      <header className="mes-notes-entete">
        <h1>Mes notes</h1>
        {moyenne && (
          <p>
            <strong>{notes.length}</strong> {notes.length > 1 ? "titres notés" : "titre noté"} ·
            moyenne <strong>{moyenne}</strong> ★
          </p>
        )}
      </header>

      {tri.length === 0 ? (
        <p className="notes-vide">Vous n'avez rien noté pour l'instant.</p>
      ) : (
        <ul className="notes-grille">
          {tri.map((n) => {
            const manga = n.item.kind === "manga";
            return (
              <li key={`${n.item.kind}-${n.item.mal_id}`} className="note-carte">
                <Link to={`${manga ? "/manga" : "/anime"}/${n.item.mal_id}`}>
                  <img
                    src={n.item.images?.jpg?.large_image_url}
                    alt={n.item.title}
                    title={n.review || n.item.title}
                  />
                </Link>
                <p className="note-etoiles" aria-label={`${n.rating} sur 5`}>
                  {etoiles(n.rating)}
                  {n.review && <span className="note-avis" title="Avec un avis"> ✎</span>}
                </p>
              </li>
            );
          })}
        </ul>
      )}
    </main>
  );
}

export default MesNotes;
