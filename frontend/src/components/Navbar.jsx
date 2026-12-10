import {Link} from "react-router-dom"

function Navbar() {
    return (
        <nav className="nav">
            <ul>
                <li> <Link to="/">Acceuil </Link></li>
                <li> <Link to="/search">Rechercher</Link></li>
                <li> <Link to="">Connexion</Link></li>
            </ul>
        </nav>
    )
}
export default Navbar;