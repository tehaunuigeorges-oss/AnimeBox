import { useEffect, useState } from "react";
import { getJSON } from "../api/client";
import "./Personnes.css";

// Affiche les personnages ou le staff d'un anime ou d'un manga.
// section vaut "characters" ou "staff".
function Personnes({ id, kind, section }) {
  const [liste, setListe] = useState(null);
  const [erreur, setErreur] = useState(false);

  useEffect(() => {
    setListe(null);
    setErreur(false);
    getJSON(`${kind === "manga" ? "/manga" : "/anime"}/${id}/${section}`)
      .then(setListe)
      .catch(() => setErreur(true));
  }, [id, kind, section]);

  if (erreur) return <p className="onglet-vide">Impossible de charger cette liste.</p>;
  if (!liste) return <p className="onglet-vide">Chargement…</p>;
  if (liste.length === 0) return <p className="onglet-vide">Aucune information disponible.</p>;

  return (
    <ul className="personnes">
      {liste.map((item) => {
        const personne = item.character ?? item.person;
        const doubleur = item.voice_actors?.find((v) => v.language === "Japanese");
        const detail = item.role ?? item.positions?.join(", ");
        return (
          <li key={`${personne.mal_id}-${detail}`} className="personne">
            <img src={personne.images?.jpg?.image_url} alt="" loading="lazy" />
            <div>
              <strong>{personne.name}</strong>
              {detail && <span>{detail}</span>}
              {doubleur && <span className="personne-va">VA : {doubleur.person.name}</span>}
            </div>
          </li>
        );
      })}
    </ul>
  );
}

export default Personnes;
