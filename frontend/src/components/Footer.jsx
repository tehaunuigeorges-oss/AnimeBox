import {Link} from "react-router-dom"
import "./Footer.css"

function Footer() {
    const annee = new Date().getFullYear();

    return(
    <footer className="footer">
      <div className="footer-inner">
        <nav className="footer-links">
          <Link to="/a-propos">À propos</Link>
          <Link to="/collection">Animés</Link>
          <Link to="/mangas">Mangas</Link>
          <Link to="/favoris">Favoris</Link>
        </nav>
        <p className="footer-credits">
            © {annee} AnimeBox. Données fournies par{" "}
            <a href="https://myanimelist.net" target="_blank" rel="noreferrer">
            MyAnimeList
          </a>{" "}
          via Jikan.
        </p>
     </div>
    </footer>
    );
}
export default Footer;