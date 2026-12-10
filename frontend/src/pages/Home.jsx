import PosterCard from "../components/PosterCard";
import { animes } from "../data/anime";
import "./Home.css"; 
function Home() {
  
    return (
    <div className="background">
        <div className="poster-grid">
        {animes.map((anime) => (
            <PosterCard key={anime.id} anime={anime} />
        ))}
        </div>
    </div>
    );
    
}
export default Home;
