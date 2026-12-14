import { useEffect, useState } from "react";
import { deleteJSON, getJSON, putJSON } from "../api/client";
import "./StarRating.css";

const ETOILES = [1, 2, 3, 4, 5];

function StarRating({ id, kind }) {
  const chemin = `${kind === "manga" ? "/manga" : "/anime"}/${id}/note`;

  const [note, setNote] = useState(0);
  const [survol, setSurvol] = useState(0);
  const [avis, setAvis] = useState("");
  const [enCours, setEnCours] = useState(true);
  const [erreur, setErreur] = useState(null);

  useEffect(() => {
    setEnCours(true);
    setErreur(null);
    getJSON(chemin)
      .then((e) => {
        setNote(e.rating);
        setAvis(e.review);
      })
      .catch((err) => {
        setNote(0);
        setAvis("");
        if (err.message !== "introuvable") setErreur("Notes indisponibles");
      })
      .finally(() => setEnCours(false));
  }, [chemin]);

  function enregistrer(valeur, texte = avis) {
    setEnCours(true);
    setErreur(null);
    putJSON(chemin, { rating: valeur, review: texte })
      .then((e) => {
        setNote(e.rating);
        setAvis(e.review);
      })
      .catch(() => setErreur("Impossible d'enregistrer la note"))
      .finally(() => setEnCours(false));
  }

  function retirer() {
    setEnCours(true);
    setErreur(null);
    deleteJSON(chemin)
      .then(() => {
        setNote(0);
        setAvis("");
      })
      .catch(() => setErreur("Impossible de retirer la note"))
      .finally(() => setEnCours(false));
  }

  const affichee = survol || note;

  return (
    <div className="notation">
      <div className="notation-etoiles" onMouseLeave={() => setSurvol(0)}>
        {ETOILES.map((n) => (
          <span key={n} className={`etoile ${affichee >= n ? "pleine" : affichee >= n - 0.5 ? "moitie" : ""}`}>
            {[n - 0.5, n].map((valeur) => (
              <button
                key={valeur}
                type="button"
                className={valeur === n ? "moitie-droite" : "moitie-gauche"}
                aria-label={`${valeur} sur 5`}
                disabled={enCours}
                onMouseEnter={() => setSurvol(valeur)}
                onClick={() => enregistrer(valeur)}
              />
            ))}
          </span>
        ))}
        <span className="notation-valeur">{note > 0 ? `${note} / 5` : "Pas noté"}</span>
        {note > 0 && (
          <button type="button" className="notation-retirer" onClick={retirer} disabled={enCours}>
            Retirer
          </button>
        )}
      </div>

      {note > 0 && (
        <form
          className="notation-avis"
          onSubmit={(e) => {
            e.preventDefault();
            enregistrer(note);
          }}
        >
          <textarea
            value={avis}
            onChange={(e) => setAvis(e.target.value)}
            maxLength={2000}
            rows={3}
            placeholder="Votre avis (facultatif)"
          />
          <button type="submit" disabled={enCours}>Enregistrer l'avis</button>
        </form>
      )}

      {erreur && <p className="favori-erreur">{erreur}</p>}
    </div>
  );
}

export default StarRating;
