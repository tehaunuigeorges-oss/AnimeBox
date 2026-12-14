import { Routes, Route } from "react-router-dom";
import Home from "./pages/Home";
import Search from "./pages/Search";
import AnimeDetail from "./pages/AnimeDetail";
import NotFound from "./pages/NotFound";
import Navbar from "./components/Navbar";
import MangaDetail from "./pages/MangaDetail";
import MesNotes from "./pages/MesNotes";
import APropos from "./pages/APropos";
import Footer from "./components/Footer"

function App() {
  return (
    <>
      <Navbar />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/search" element={<Search />} />
        <Route path="/anime/:id" element={<AnimeDetail />} />
        <Route path="/notes" element={<MesNotes />} />
        <Route path="/a-propos" element={<APropos />} />
        <Route path="*" element={<NotFound />} />
        <Route path="/manga/:id" element={< MangaDetail/>} />
      </Routes>
      <Footer />
    </>
  );
}

export default App;
