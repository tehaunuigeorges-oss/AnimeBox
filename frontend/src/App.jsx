import { Routes, Route } from "react-router-dom";
import Home from "./pages/Home";
import Search from "./pages/Search";
import AnimeDetail from "./pages/AnimeDetail";
import NotFound from "./pages/NotFound";
import Navbar from "./components/Navbar";
import MangaDetail from "./pages/MangaDetail";
import Footer from "./components/Footer";
import Catalogue from "./pages/Catalogue";
import Favoris from "./pages/Favoris";
import MesNotes from "./pages/MesNotes";
import APropos from "./pages/APropos";
import Connexion from "./pages/Connexion";
import Inscription from "./pages/Inscription";

function App() {
  return (
    <>
      <Navbar />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/search" element={<Search />} />
        <Route path="/anime/:id" element={<AnimeDetail />} />
        <Route path="/manga/:id" element={<MangaDetail />} />
        <Route path="/collection" element={<Catalogue kind="anime" />} />
        <Route path="/mangas" element={<Catalogue kind="manga" />} />
        <Route path="/favoris" element={<Favoris />} />
        <Route path="/notes" element={<MesNotes />} />
        <Route path="/a-propos" element={<APropos />} />
        <Route path="/connexion" element={<Connexion />} />
        <Route path="/inscription" element={<Inscription />} />
        <Route path="*" element={<NotFound />} />
      </Routes>
      <Footer />
    </>
  );
}


export default App;