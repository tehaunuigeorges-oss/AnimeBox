import { Link } from "react-router-dom";
import "./BientotDispo.css";

function BientotDispo({ titre }) {
  return (
    <main className="bientot">
      <span className="bientot-fleur" aria-hidden="true">✿</span>
      <h1 className="bientot-titre">{titre}</h1>
      <p className="bientot-texte">
        Cette fonctionnalité arrive prochainement.
        <br />
        En attendant, tes favoris et tes notes sont déjà enregistrés.
      </p>
      <div className="bientot-liens">
        <Link to="/" className="bientot-bouton">Retour à l'accueil</Link>
        <Link to="/collection" className="bientot-bouton bientot-bouton--secondaire">
          Parcourir les animés
        </Link>
      </div>
    </main>
  );
}

export default BientotDispo;