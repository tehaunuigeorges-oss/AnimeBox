import { useEffect, useState } from "react";
import { getJSON } from "../api/client";
import "./Home.css";
import flower from "../assets/flower.png";
import { useSearchParams } from "react-router-dom";
import { Link } from "react-router-dom";
import fond from "../assets/fond.jpg";
import Section from "../components/Section";
function Home() {
  const [saison, setSaison] = useState([]);
  const [top, setTop] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [searchParams, setSearchParams] = useSearchParams();
  const mode = searchParams.get("type") ?? "anime";

  useEffect(() => {
    setLoading(true);
    setError(null);
    if (mode === "anime") {
      Promise.all([getJSON("/"), getJSON("/collection?per_page=12")])
        .then(([saisonData, topData]) => {
          setSaison(saisonData);
          setTop(topData.page.items);
        })
        .catch((e) => setError(e.message))
        .finally(() => setLoading(false));
    } else {
      getJSON("/manga?per_page=12")
        .then((data) => {
          setSaison([]);
          setTop(data.page.items);
        })
        .catch((e) => setError(e.message))
        .finally(() => setLoading(false));
    }
  }, [mode]);

  return (
    <>
      <section>
        <div className="acceuil">
          <img className="fond" src={fond} alt="fond d'acceuil" />
          <div className="fond-text">
            <h1 className="Bigtext">
              Suivez les animés et mangas que vous regardez
            </h1>
            <p className="text">
              Notez-les, gardez une trace de vos lectures <br /> et partagez vos
              coups de cœur !
            </p>
            <Link className="button-home" to="/inscription">
              Créer un compte{" "}
            </Link>
          </div>
        </div>
      </section>
      <div className="switch-bar">
        <span
          className={mode === "anime" ? "switch-label actif" : "switch-label"}
        >
          Animés
        </span>
        <button
          className="switch-fleur"
          type="button"
          onClick={() =>
            setSearchParams({ type: mode === "anime" ? "manga" : "anime" })
          }
        >
          <img src={flower} alt="Changer entre animés et mangas" />
        </button>
        <span
          className={mode === "manga" ? "switch-label actif" : "switch-label"}
        >
          Mangas
        </span>
      </div>

      <div className="background"></div>

      {loading ? (
        <p>Chargement…</p>
      ) : error ? (
        <p>Erreur : {error}</p>
      ) : (
        <>
          {mode === "anime" && (
            <Section titre="Saison en cours" items={saison} />
          )}
          <Section
            titre={mode === "anime" ? "Top animés" : "Top mangas"}
            items={top}
          />
        </>
      )}
    </>
  );
}

export default Home;
