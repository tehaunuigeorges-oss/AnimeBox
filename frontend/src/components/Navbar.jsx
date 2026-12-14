import { useState } from "react";
import { Link, NavLink, useNavigate } from "react-router-dom";
import logo from "../assets/logo.png";
import "./Navbar.css";

function Navbar() {
  const [recherche, setRecherche] = useState("");
  const navigate = useNavigate();

  function lancerRecherche(e) {
    e.preventDefault();
    const q = recherche.trim();
    if (q) {
      navigate(`/search?q=${encodeURIComponent(q)}`);
    }
  }

  return (
    <nav className="nav">
      <div className="nav-inner">
        <Link to="/" className="nav-brand">
          <img src={logo} alt="AnimeBox" className="nav-logo" />
        </Link>

        <ul className="nav-links">
          <li><NavLink to="/connexion">Connexion</NavLink></li>
          <li><NavLink to="/inscription">Créer un compte</NavLink></li>
          <li><NavLink to="/collection">Animés</NavLink></li>
          <li><NavLink to="/mangas">Mangas</NavLink></li>
          <li><NavLink to="/favoris">Favoris</NavLink></li>
          <li><NavLink to="/notes">Mes notes</NavLink></li>
        </ul>

        <form className="nav-search" onSubmit={lancerRecherche}>
          <input
            type="search"
            placeholder="Rechercher..."
            value={recherche}
            onChange={(e) => setRecherche(e.target.value)}
            aria-label="Rechercher un animé"
          />
        </form>
      </div>
    </nav>
  );
}

export default Navbar;