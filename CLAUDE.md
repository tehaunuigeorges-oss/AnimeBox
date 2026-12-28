# AnimeBox : mémoire du projet pour Claude

Ce fichier est lu au début de chaque session Claude Code, sur PC comme dans le cloud. C'est la mémoire partagée du projet : ce qui n'est pas écrit ici (ou dans le dépôt) ne passe pas d'un appareil à l'autre.

Site type Letterboxd pour animés et mangas : back-end Go (`backend/`) qui expose une API JSON, front-end React + Vite (`frontend/`). Les données viennent de notre propre instance de Jikan v4.

Le `README.md` contient la liste des routes, les variables d'environnement et la procédure de mise en ligne. S'y référer, et le mettre à jour quand une route ou une variable change.

## Mettre à jour cette mémoire

- Quand l'utilisateur dit « retiens », « souviens-toi » ou prend une décision qui compte pour la suite, l'ajouter dans « Décisions et notes » en bas, avec la date.
- Une note par ligne, courte. Corriger ou supprimer une note devenue fausse plutôt que d'en ajouter une qui la contredit.
- Jamais de mot de passe, de clé ou d'information personnelle : ce fichier est versionné.

## Commandes

Back-end, **depuis `backend/`** (les favoris et les notes sont écrits dans `data/`, relatif au dossier courant) :

```sh
go run ./cmd/api     # http://localhost:8080
go vet ./...
go test ./...
go build ./...       # vérifie la compilation, sans créer de binaire
```

Front-end, depuis `frontend/` :

```sh
npm install
npm run dev          # http://localhost:5173, demande un .env avec VITE_API_URL=http://localhost:8080
npm run build
npm run lint
```

- La CI (`.github/workflows/ci.yml`) ne vérifie que le back-end (vet, build, test). Pour le front, lancer `npm run build` soi-même. Il n'a pas de tests.
- `npm run lint` signalait déjà 11 erreurs `react-hooks/set-state-in-effect` au 28/12/2026. Ne pas en ajouter d'autres.
- L'API Jikan n'est joignable que depuis le serveur ou via Tailscale. Ailleurs, une session cloud par exemple, le serveur démarre mais les routes qui interrogent Jikan répondent 502. Ce n'est pas un bug du code.

## Back-end

- Go 1.27, **bibliothèque standard uniquement** : ne pas ajouter de dépendance sans demander.
- Le module s'appelle `backend` (imports `backend/internal/...`).
- Routes déclarées dans `internal/server/routes.go`, avec la syntaxe `"GET /anime/{id}"`. Les handlers sont des fonctions `handleXxx(...)` qui renvoient un `http.HandlerFunc`.
- Réponses toujours en JSON, avec `writeJSON` et `writeError` (`internal/server/json.go`). Passer les listes dans `orEmpty` pour renvoyer `[]` et non `null`.
- Erreurs : `api.ErrNotFound` donne un 404, Jikan indisponible donne un 502 avec la constante `unavailable`. Le détail va dans les logs, un message en français va au client.
- Animés et mangas partagent la structure `models.Anime`. Dans les données et les stores, `Kind` vaut `"manga"` pour un manga et `""` (pas `"anime"`) pour un animé. Exceptions : `Browse`, `Genres`, `Types` et `handleCollection` reçoivent `"anime"` ou `"manga"`.
- Les listes en cache dans `api.Client` sont partagées entre les requêtes : les cloner avant de les modifier (voir `TopManga`).
- Favoris et notes : fichiers JSON protégés par un mutex.
- L'origine autorisée (CORS et protection cross-origin) est écrite en dur dans `internal/server/cors.go` : `http://localhost:5173`.

## Front-end

- React 19, React Router 7, JavaScript (pas de TypeScript), CSS simple : un fichier `.css` à côté de chaque composant ou page.
- Tous les appels au back-end passent par `src/api/client.js` (`getJSON`, `postJSON`, `putJSON`, `deleteJSON`), jamais par `fetch` directement.
- Une ressource absente lève une erreur dont le message est `"introuvable"`. Les pages testent cette valeur.
- `kind` vaut `"anime"` ou `"manga"` dans les props. Il faut donc le convertir pour le comparer aux données de l'API (voir `FavoriButton.jsx`).
- Les adresses du site diffèrent de celles de l'API : `/mangas` (site) et `/manga` (API), `/search` (site) et `/recherche` (API).
- `AnimeDetail.jsx` et `MangaDetail.jsx` sont presque identiques et partagent `AnimeDetail.css` : reporter les changements dans les deux.
- Connexion et Inscription sont des pages provisoires : il n'y a pas encore de comptes, favoris et notes sont communs à tous les visiteurs.

## Conventions

- Interface, messages d'erreur, commentaires et commits en français. Répondre à l'utilisateur en français.
- Côté front, les noms de variables et de fonctions sont surtout en français (`basculer`, `erreur`, `onglets`). Côté Go, ils sont en anglais.
- Ne pas versionner `.env`, `backend/data/`, `frontend/dist/` ni `node_modules/`.
- `backend/animebox` (binaire Linux) et `vite-AnimeBox/` (restes de `node_modules`) sont versionnés, sans doute par erreur. Ne pas les modifier ni les supprimer sans demander.

## Décisions et notes

- 28/12/2026 : création de ce fichier pour partager la mémoire entre le PC et le téléphone.
