# AnimeBox

## Présentation

AnimeBox est un site web consacré aux animes et aux mangas, dans l'esprit d'un carnet de découvertes. Il récupère ses données auprès d'une API REST et les affiche dans des pages générées en Go.

Fonctionnalités, toutes implémentées à la main en Go :

- recherche par titre, studio (anime) ou auteur (manga) ;
- filtres cumulables par genre, type et année ;
- pagination avec 10, 20 ou 30 résultats par page ;
- favoris enregistrés dans un fichier JSON, communs à tous les visiteurs ;
- bascule entre le côté anime et le côté manga.

La recherche et les filtres portent sur les titres les mieux classés chargés depuis l'API (environ 100 par côté).

## Prérequis

- Go 1.27.1 ou plus récent
- Un accès à Internet pour joindre l'API

Aucune bibliothèque externe n'est utilisée.

## Installation et lancement

```sh
git clone https://github.com/tehaunuigeorges-oss/AnimeBox.git
cd AnimeBox/backend
go run ./cmd/api
```

Ouvrir ensuite http://localhost:8080.

Le serveur doit être lancé depuis le dossier `backend` : les favoris sont écrits dans `backend/data/favorites.json`.

Variables d'environnement facultatives :

| Variable | Rôle | Valeur par défaut |
|---|---|---|
| `PORT` | port du serveur | `8080` |
| `API_URL` | adresse de l'API | `https://vmi2872566.tailfb9355.ts.net/v4` |

## Routes

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | accueil et animes de la saison |
| GET | `/collection` | collection d'animes, filtres et pagination |
| GET | `/anime/{id}` | détail d'un anime |
| GET | `/recherche?q=` | recherche d'animes |
| GET | `/manga` | collection de mangas, filtres et pagination |
| GET | `/manga/{id}` | détail d'un manga |
| GET | `/manga/recherche?q=` | recherche de mangas |
| GET | `/favoris` | liste des favoris |
| POST | `/favoris/{id}` | ajouter un anime aux favoris |
| POST | `/favoris/{id}/supprimer` | retirer un anime |
| POST | `/manga/favoris/{id}` | ajouter un manga aux favoris |
| POST | `/manga/favoris/{id}/supprimer` | retirer un manga |
| GET | `/a-propos` | présentation et retour d'expérience |

Les filtres s'écrivent dans l'adresse : `genre`, `type`, `year`, `per_page` et `page`.

Toute autre adresse affiche une page 404.

## API utilisée

API REST au format JSON, compatible avec [Jikan v4](https://docs.api.jikan.moe/) (données de MyAnimeList), hébergée sur notre serveur.

| Endpoint | Description |
|---|---|
| `GET /top/anime` | animes les mieux classés (collection et recherche) |
| `GET /seasons/now` | animes de la saison (accueil) |
| `GET /anime/{id}` | détail d'un anime |
| `GET /top/manga` | mangas les mieux classés (collection et recherche) |
| `GET /manga/{id}` | détail d'un manga |

Seul le paramètre `page` de l'API est utilisé, pour charger la liste. La recherche, les filtres et la pagination du site sont faits en Go.

Si l'API est indisponible, le site affiche un message d'erreur et reste en marche. Les favoris restent consultables.
