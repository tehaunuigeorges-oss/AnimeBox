# AnimeBox

AnimeBox est un site consacré aux animés et aux mangas, dans l'esprit de Letterboxd : on parcourt le catalogue, on consulte les fiches, on garde ses favoris et on note ce qu'on a vu ou lu.

Le projet est composé de deux parties :

- un **back-end en Go** qui expose une API JSON ;
- un **front-end en React** (Vite) qui affiche le site.

Les données viennent de MyAnimeList, via notre propre instance de l'API [Jikan v4](https://docs.api.jikan.moe/) hébergée sur notre serveur.

## 👉 Voir le site

Le site est en ligne, il n'y a rien à installer : il suffit d'ouvrir

### **https://animebox.usuba.fr**

dans un navigateur.

Lancer le projet en local n'est utile que pour travailler sur le code (voir [Installation et lancement en local](#installation-et-lancement-en-local)). En local, le back-end doit pouvoir joindre notre API Jikan, qui n'est accessible que depuis notre réseau.

## Fonctionnalités

- **Accueil** : animés de la saison en cours et top des animés, ou top des mangas grâce au bouton de bascule.
- **Catalogue** des animés et des mangas :
  - sans filtre, le top des mieux classés ;
  - avec des filtres (genre, type, année), une recherche dans **tout le catalogue**, triée par popularité ;
  - pagination de 10, 20 ou 30 résultats par page.
- **Recherche** par titre, avec suggestions en direct dans la barre de navigation.
- **Fiches détaillées** : synopsis, informations, genres, bande-annonce, personnages et doubleurs, staff.
- **Favoris** : ajout et retrait depuis les fiches, page dédiée avec onglets Animés / Mangas.
- **Notes** : note de 0,5 à 5 étoiles et avis écrit, page « Mes notes ».
- **Communauté** : répartition des votes et avis des membres de MyAnimeList.
- **Easter eggs** cachés dans la recherche.

## Technologies

| Partie | Outils |
|---|---|
| Back-end | Go 1.27, bibliothèque standard uniquement (`net/http`, `encoding/json`) |
| Front-end | React 19, React Router 7, Vite 8, CSS |
| Données | Jikan v4 auto-hébergé (Docker : Jikan, MongoDB, Redis, Typesense) |
| Stockage | Fichiers JSON (`backend/data/`) |
| Mise en ligne | VPS, Caddy (HTTPS), pm2 |

## Arborescence

```
AnimeBox/
├── backend/
│   ├── cmd/api/            point d'entrée du serveur
│   ├── internal/
│   │   ├── api/            client Jikan (appels, cache, recherche avancée)
│   │   ├── catalog/        filtres et pagination
│   │   ├── config/         variables d'environnement
│   │   ├── favorites/      enregistrement des favoris
│   │   ├── models/         structures des données
│   │   ├── ratings/        enregistrement des notes
│   │   └── server/         routes et handlers HTTP
│   └── data/               favoris et notes (créé au lancement, non versionné)
├── frontend/
│   ├── public/
│   └── src/
│       ├── api/            fonctions d'appel au back-end
│       ├── assets/         logo, images
│       ├── components/     Navbar, PosterCard, Section, StarRating...
│       └── pages/          Home, Catalogue, AnimeDetail, Favoris, MesNotes...
└── docs/
```

## Prérequis

- [Go](https://go.dev/dl/) 1.27 ou plus récent
- [Node.js](https://nodejs.org/) 20 ou plus récent

## Installation et lancement en local

> Pour simplement consulter le site, utilisez **https://animebox.usuba.fr**. Cette partie sert uniquement à lancer le code sur sa machine.

```sh
git clone https://github.com/tehaunuigeorges-oss/AnimeBox.git
cd AnimeBox
```

### 1. Back-end

```sh
cd backend
go run ./cmd/api
```

Le serveur démarre sur http://localhost:8080. Il doit être lancé depuis le dossier `backend`, car les favoris et les notes sont écrits dans `backend/data/`.

### 2. Front-end

Dans un second terminal :

```sh
cd frontend
npm install
```

Créer un fichier `frontend/.env` :

```
VITE_API_URL=http://localhost:8080
```

Puis lancer le site :

```sh
npm run dev
```

Le site est disponible sur http://localhost:5173.

## Variables d'environnement

**Back-end** (facultatives) :

| Variable | Rôle | Valeur par défaut |
|---|---|---|
| `PORT` | port du serveur | `8080` |
| `API_URL` | adresse de l'API Jikan | `https://vmi2872566.tailfb9355.ts.net/v4` |

**Front-end** :

| Fichier | Contenu | Utilisé par |
|---|---|---|
| `.env` | `VITE_API_URL=http://localhost:8080` | `npm run dev` |
| `.env.production` | `VITE_API_URL=/api` | `npm run build` |

## Routes de l'API (back-end)

Toutes les réponses sont en JSON.

### Animés

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | animés de la saison (accueil) |
| GET | `/collection` | catalogue : top, ou recherche filtrée |
| GET | `/anime/{id}` | fiche d'un animé |
| GET | `/anime/{id}/characters` | personnages et doubleurs |
| GET | `/anime/{id}/staff` | staff |
| GET | `/anime/{id}/communaute` | votes et avis MyAnimeList |
| GET | `/recherche?q=` | recherche par titre |

### Mangas

| Méthode | Route | Description |
|---|---|---|
| GET | `/manga` | catalogue : top, ou recherche filtrée |
| GET | `/manga/{id}` | fiche d'un manga |
| GET | `/manga/{id}/characters` | personnages |
| GET | `/manga/{id}/communaute` | votes et avis MyAnimeList |
| GET | `/manga/recherche?q=` | recherche par titre |

Paramètres des catalogues : `genre`, `type`, `year`, `page` et `per_page` (10, 20 ou 30).

### Favoris

| Méthode | Route | Description |
|---|---|---|
| GET | `/favoris` | liste des favoris (animés et mangas) |
| POST | `/favoris/{id}` | ajouter un animé |
| POST | `/favoris/{id}/supprimer` | retirer un animé |
| POST | `/manga/favoris/{id}` | ajouter un manga |
| POST | `/manga/favoris/{id}/supprimer` | retirer un manga |

### Notes

| Méthode | Route | Description |
|---|---|---|
| GET | `/notes` | toutes les notes |
| GET | `/anime/{id}/note` | note d'un animé |
| PUT | `/anime/{id}/note` | noter un animé (`{"rating": 4.5, "review": "..."}`) |
| DELETE | `/anime/{id}/note` | supprimer la note |
| GET, PUT, DELETE | `/manga/{id}/note` | même chose pour un manga |

Toute autre adresse renvoie une erreur 404 en JSON.

## API externe : Jikan

L'API publique de Jikan n'étant plus disponible, nous hébergeons notre propre instance de Jikan v4 sur notre VPS (avec Docker). Elle n'est accessible qu'en local sur le serveur et, pour l'équipe, via Tailscale.

| Endpoint Jikan | Utilisé pour |
|---|---|
| `GET /top/anime`, `GET /top/manga` | top des catalogues |
| `GET /seasons/now` | animés de la saison |
| `GET /anime`, `GET /manga` | recherche par titre et catalogue filtré |
| `GET /genres/anime`, `GET /genres/manga` | liste des genres des filtres |
| `GET /anime/{id}`, `GET /manga/{id}` | fiches |
| `GET /anime/{id}/characters`, `/staff` | personnages et staff |
| `GET /{type}/{id}/statistics`, `/reviews` | votes et avis de la communauté |

Les réponses sont gardées en cache côté back-end (10 minutes pour les listes, 24 heures pour les genres). Si l'API est indisponible, le site affiche un message d'erreur sans planter.

## Mise en ligne

Le site est accessible sur **https://animebox.usuba.fr** et tourne sur notre VPS :

- **Caddy** sert le front (`frontend/dist`) et gère le HTTPS ;
- les adresses `/api/*` sont transmises au back-end Go, lancé avec **pm2** sur le port 8090 ;
- le back-end interroge Jikan en local (`http://127.0.0.1:8080/v4`).

Mise à jour :

```sh
# Front-end (depuis frontend/)
npm run build
# puis envoyer le dossier dist sur le serveur

# Back-end (depuis backend/, compilation pour Linux)
GOOS=linux GOARCH=amd64 go build -o animebox ./cmd/api
# puis l'envoyer sous le nom animebox.new, et sur le serveur :
# mv animebox.new animebox && pm2 restart animebox
```

## Limites connues

- **Pas encore de comptes** : les pages Connexion et Inscription sont à venir. Les favoris et les notes sont donc communs à tous les visiteurs.
- **Filtre par année** : Jikan filtre sur les dates de début et de fin de diffusion. Une série commencée une année et terminée une autre n'apparaît pas dans le filtre de son année de début.
- **Résultats filtrés** : 25 résultats au maximum par page (limite de Jikan).

## Équipe

- Noah Bernadet
- Tehaunui Georges

Données fournies par [MyAnimeList](https://myanimelist.net) via [Jikan](https://jikan.moe).