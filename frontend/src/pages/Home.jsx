import { useEffect, useState } from "react";
import PosterCard from "../components/PosterCard";
import { getJSON } from "../api/client";
import "./Home.css";

function Home() {
  const [animes, setAnimes] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    getJSON("/")
      .then(setAnimes)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Chargement…</p>;
  if (error) return <p>Erreur : {error}</p>;

  return (
    <div className="poster-grid">
      {animes.map((anime) => (
        <PosterCard key={anime.mal_id} anime={anime} />
      ))}
    </div>
  );
}

export default Home;