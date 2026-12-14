import "./APropos.css";

function APropos() {
  return (
    <main className="apropos">
      <h1>À propos d'AnimeBox</h1>
      <p className="apropos-intro">
        AnimeBox, c'est le Letterboxd des animes et des mangas : un endroit pour garder une trace
        de ce que vous regardez et lisez, donner votre avis et trouver votre prochaine découverte.
      </p>

      <section>
        <h2>Notre histoire</h2>
        <p>
          AnimeBox est né d'une passion commune pour les animes et les mangas. Nous avons voulu en
          faire un projet concret, dans le cadre de notre module de développement et de
          consommation d'API.
        </p>
      </section>

      <section>
        <h2>Ce que vous pouvez faire</h2>
        <ul>
          <li>Rechercher des animes et des mangas</li>
          <li>Consulter leur fiche</li>
          <li>Les noter et donner votre avis</li>
          <li>Construire votre liste personnelle</li>
        </ul>
      </section>

      <section>
        <h2>L'équipe</h2>
        <p>Tehaunui Georges et Noah Bernadet</p>
      </section>

      <section>
        <h2>Les données</h2>
        <p>
          Les informations sur les animes et les mangas proviennent de MyAnimeList, via une
          instance de l'API Jikan que nous hébergeons nous-mêmes.
        </p>
      </section>

      <p className="apropos-mention">
        AnimeBox est un projet étudiant, sans affiliation avec MyAnimeList, Jikan ni Letterboxd.
      </p>
    </main>
  );
}

export default APropos;
