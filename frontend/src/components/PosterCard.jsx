import {Link} from "react-router-dom"
import "./PosterCard.css"


function PosterCard({ anime }) {
    return(
    
          <Link className="poster-card" to={`/${ anime.kind === "manga" ? "manga" :"anime" }/${anime.mal_id}`}><img className="img" src={anime.images.jpg.large_image_url} alt={anime.title} /> <span className="poster-card__title">{anime.title}</span></Link>
       

    ) 
}
export default PosterCard;