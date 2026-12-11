import {Link} from "react-router-dom"
import "./PosterCard.css"


function PosterCard({ anime }) {
    return(
    
          <Link to={`/anime/${anime.mal_id}`}><img className="img" src={anime.images.jpg.large_image_url} alt={anime.title} /></Link>
       

    ) 
}
export default PosterCard;