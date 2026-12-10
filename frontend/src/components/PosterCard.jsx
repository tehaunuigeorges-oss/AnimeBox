import {Link} from "react-router-dom"
import "./PosterCard.css"


function PosterCard({ anime }) {
    return(
    
          <Link to="${anime.id}"> <img className="img" src={anime.poster} alt="${anime.title}"/></Link>
       

    ) 
}
export default PosterCard;