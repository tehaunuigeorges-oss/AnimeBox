import PosterCard from "./PosterCard";
import "./Section.css";
import { useRef } from "react";


function Section({titre, items}) {
  const rangee = useRef(null);
  function defiler(sens) {
    rangee.current.scrollBy({
      left: sens * rangee.current.clientWidth,
      behavior: "smooth",
    });
  }
    return(
       <section className="section">
        <h2 className="titre">{titre}</h2>
        <div className="rangee-wrapper">
        <button className="fleche fleche--gauche"  type="button" onClick={() => defiler(-1)} > ‹ </button>
        <div className="poster-grid" ref={rangee}> {items.map((item) => (
          <PosterCard key={item.mal_id} anime={item} />
        ))}</div>
         <button className="fleche fleche--droite"  type="button" onClick={() => defiler(+1)} > › </button>
         </div>
       </section>

    ) 
}
export default Section;