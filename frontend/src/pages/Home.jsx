import { useEffect, useState } from "react";
import PosterCard from "../components/PosterCard";
import { getJSON } from "../api/client";
import "./Home.css";
import flower from "../assets/flower.png";

function Home() {
  const [animes, setAnimes] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [ mode , setMode ] = useState( "anime" );

  useEffect(() => {
    setLoading(true);
    setError(null);
    getJSON(mode === "anime" ? "/" : "/manga")
      .then((data) => setAnimes( mode === "anime" ? data : data.page.items ))
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, [mode]);

  if (loading) return <p>Chargement…</p>;
  if (error) return <p>Erreur : {error}</p>;

  return (
    <>
      <p>Mode : { mode }</p>
         
     <button className="switch-fleur" type="button" onClick={() => setMode(mode === "anime" ? "manga" : "anime") }>   
      <img  src={flower} alt="Changer entre animés et mangas"/> 
     </button>

  
      <div className="background"></div>
      <div className="poster-grid">
        {animes.map((anime) => (
          <PosterCard key={anime.mal_id} anime={anime} />
        ))}
      </div>
    </>
  );
}

export default Home;