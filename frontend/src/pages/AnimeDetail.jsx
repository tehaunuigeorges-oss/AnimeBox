import { useParams } from "react-router-dom";

function AnimeDetail() {
const {id} = useParams();
    return (
        <div>
            <h1> Fiche de l'Anime </h1>
            <p> Id de l'anime {id}</p>
        </div>
    );

    }
    export default AnimeDetail;