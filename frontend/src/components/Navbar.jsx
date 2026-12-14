import { useEffect, useRef, useState } from "react";
import { Link, NavLink, useNavigate } from "react-router-dom";
import { getJSON } from "../api/client";
import logo from "../assets/logo.png";
import "./Navbar.css";

function Navbar() {
  const [recherche, setRecherche] = useState("");
  const [suggestions, setSuggestions] = useState([]);
  const [ouvert, setOuvert] = useState(false);
  const zoneRecherche = useRef(null);
  const navigate = useNavigate();

  useEffect(() => {
    const q = recherche.trim();
    if (q.length < 2) {
      setSuggestions([]);
      return;
    }

    let annule = false; 
    const minuteur = setTimeout(() => {
      getJSON(`/recherche?q=${encodeURIComponent(q)}`)
        .then((data) => {
          if (!annule) setSuggestions((data.results ?? []).slice(0, 6));
        })
        .catch(() => {
          if (!annule) setSuggestions([]);
        });
    }, 20);


    return () => {
      annule = true;
      clearTimeout(minuteur);
    };
  }, [recherche]);

  useEffect(() => {
    function clicDehors(e) {
      if (zoneRecherche.current && !zoneRecherche.current.contains(e.target)) {
        setOuvert(false);
      }
    }
    document.addEventListener("mousedown", clicDehors);
    return () => document.removeEventListener("mousedown", clicDehors);
  }, []);

  function fermer() {
    setOuvert(false);
    setRecherche("");
    setSuggestions([]);
  }


  function lancerRecherche(e) {
    e.preventDefault();
    const q = recherche.trim();
    if (q) {
      navigate(`/search?q=${encodeURIComponent(q)}`);
      fermer();
    }
  }

  // Clic sur une suggestion : fiche de l'animé.
  function choisir(anime) {
    navigate(`/anime/${anime.mal_id}`);
    fermer();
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

        <div className="nav-search" ref={zoneRecherche}>
          <form onSubmit={lancerRecherche}>
            <input
              type="search"
              placeholder="Rechercher..."
              value={recherche}
              onChange={(e) => {
                setRecherche(e.target.value);
                setOuvert(true);
              }}
              onFocus={() => setOuvert(true)}
              onKeyDown={(e) => {
                if (e.key === "Escape") setOuvert(false);
              }}
              aria-label="Rechercher un animé"
              autoComplete="off"
            />
          </form>

          {ouvert && suggestions.length > 0 && (
            <ul className="nav-suggestions">
              {suggestions.map((anime) => (
                <li key={anime.mal_id}>
                  <button type="button" onClick={() => choisir(anime)}>
                    <img src={anime.images.jpg.small_image_url} alt="" />
                    <span className="nav-suggestion-titre">{anime.title}</span>
                    {anime.year > 0 && (
                      <span className="nav-suggestion-annee">{anime.year}</span>
                    )}
                  </button>
                </li>
              ))}
              <li>
                <button type="button" className="nav-suggestion-tout" onClick={lancerRecherche}>
                  Voir tous les résultats
                </button>
              </li>
            </ul>
          )}
        </div>
      </div>
    </nav>
  );
}

export default Navbar;