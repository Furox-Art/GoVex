# GoX — Framework Web Fullstack Go-First

> **La DX moderne d'un framework à composants, avec Go comme moteur natif — 1 seul binaire, zéro Node.js, zéro boilerplate API.**

---

## 1. Vision & Problème résolu

Aujourd'hui, un développeur qui veut construire une application web moderne avec Go fait face à 3 compromis frustrants :

| Approche actuelle | Forces | Limites |
| :--- | :--- | :--- |
| **Fullstack JS** (Next.js, SvelteKit, Nuxt) | DX fluide, serveur + client unifiés | Prisonnier de Node.js côté serveur (RAM, `node_modules`, cold starts, concurrence limitée) |
| **Go API + React/Vue séparé** | Backend Go rapide + UI riche | Double stack, double build, double typage, boilerplate REST/JSON, SSR complexe |
| **Go + Templ + HTMX / Alpine.js** | 1 binaire Go, zéro Node.js | Plafond de verre sur l'interactivité riche ; JS non typé dans des attributs HTML |

### La promesse de GoX

GoX comble ce manque avec une approche **Go-first** :
1. **Go est le langage principal** du composant (données, logique métier, types forts, état, gestion d'erreurs).
2. **HTML intégré (façon JSX)** directement compilé en Go pur pour un rendu SSR ultra-rapide.
3. **Switch ponctuel vers du vrai JS (`@js(...)`)** uniquement quand il faut interagir avec le navigateur (`window.prompt`, `localStorage`, clipboard, DOM, animations) — sans gros bloc `client {}` qui pollue le code et sans cacher les APIs web derrière des wrappers fragiles.
4. **Zéro boilerplate API** : pas de routes REST manuelles, pas de `fetch()`, pas de synchronisation manuelle de types.
5. **Single Binary** : `gox build` produit un exécutable natif unique (Go + micro-assets embarqués).

---

## 2. Système modulaire (`_mod.gox`)

Inspiré du système de mapping d'alias de XRU, épuré (sans `::` ni `@map`).

À la racine du projet, un fichier `_mod.gox` déclare les alias de dossiers :

```go
// _mod.gox
map {
    root       -> "./src/App.gox"
    ui         -> "./src/components/ui/"
    services   -> "./src/services/"
    styles     -> "./src/styles/"
}
```

Dans n'importe quel fichier `.gox`, les imports natifs utilisent ces alias :

```go
from "ui" use { Card, Button, Badge }
from "ui/forms" use Input as TextInput
from "services" use db
```

---

## 3. Signature officielle d'un fichier `.gox`

Un fichier `.gox` est dédié aux **composants UI** — il ne remplace pas les fichiers `.go` (la grosse logique backend, les modèles DB et les packages purs restent dans des `.go`).

### Structure stricte en 4 sections

1. **`mod <nom>`** — Déclaration du module GoX.
2. **`from "..." use ...`** — Imports natifs GoX (via `_mod.gox`).
3. **`import ( ... )`** — Imports Go standards (pour la logique Go dans le composant).
4. **`export component ...`** — Définition de composants avec :
   - Logique Go normale en haut (données, `state`, handlers, *early returns*).
   - Switch ponctuel vers le navigateur via **`@js(...)`** + injection explicite Go → JS via **`$var`**.
   - **`return (...)` obligatoire** pour la vue HTML.

### Règles de frontière Go ↔ Navigateur

- **`@js(...)`** : le symbole `@` n'existe pas dans la grammaire Go → **zéro conflit de syntaxe** et repère visuel immédiat.
  - Exécution simple : `@js(navigator.clipboard.writeText($title))`
  - Exécution avec valeur de retour vers Go : `name := @js(window.prompt("Nom :", $current))`
  - Interaction 100% locale dans le HTML (zéro aller-retour serveur) : `onClick={@js(window.scrollTo(0, 0))}`
- **`$var`** : préfixe obligatoire pour injecter une variable Go dans `@js(...)`.
  - Rend explicite ce qui traverse la frontière serveur → navigateur.
  - Empêche toute fuite accidentelle de variables sensibles Go (`db`, secrets, tokens…).

### Exemple complet : `TaskBoard.gox`

```go
mod tasks

from "ui" use { Card, Button, Badge }
from "services" use db

import (
    "strings"
)

export component TaskBoard(projectID int) {
    // 1. Chargement serveur & early return idiomatique Go
    tasks, err := db.GetTasks(projectID)
    if err != nil {
        return <p class="error">Impossible de charger les tâches</p>
    }

    // 2. État réactif géré en Go
    state items = tasks
    state input = ""

    // 3. Handlers en Go pur + switch ponctuel @js(...)
    onCreate := func() {
        title := strings.TrimSpace(input)
        if title == "" {
            @js(window.alert("Le titre ne peut pas être vide"))
            return
        }

        created, err := db.CreateTask(projectID, title)
        if err != nil {
            @js(console.error("Erreur:", $err.Error()))
            return
        }

        items = append(items, created)
        input = ""
    }

    onRename := func(id int, current string) {
        newTitle := @js(window.prompt("Nouveau titre :", $current))
        if newTitle != "" {
            db.RenameTask(id, newTitle)
            @js(navigator.clipboard.writeText($newTitle))
        }
    }

    // 4. Vue HTML (return obligatoire)
    return (
        <Card title="Tâches du projet">
            <form onSubmit={onCreate}>
                <input bind={input} placeholder="Nouvelle tâche..." />
                <Button type="submit">Ajouter</Button>
            </form>

            <ul>
                @go(
                    for _, item := range items {
                        <li class={item.Done ? "done" : ""}>
                            <span>{item.Title}</span>
                            <Badge label={item.Status} />
                            <button onClick={() => onRename(item.ID, item.Title)}>
                                Renommer
                            </button>
                        </li>
                    }
                )
            </ul>

            <button onClick={@js(window.scrollTo(0, 0))}>
                Haut de page
            </button>
        </Card>
    )
}
```

---

## 4. Architecture technique (Dev & Prod)

### Dossier caché `.gox/` (géré automatiquement, gitignored)

```text
.gox/
├── gen/        # Fichiers .go générés depuis les .gox (découpés par package)
├── client/     # Micro-runtime JS (~3-5 Ko) + CSS bundlés via esbuild (lib Go)
├── cache/      # Hashes AST des .gox + cache de build incrémental Go
└── dev-server  # Binaire dev courant (remplacé à chaud par gox dev)
```

> **Zéro Node.js même en développement :** `esbuild` est écrit en Go et s'importe directement comme librairie dans le CLI `gox`.

### Workflow `gox dev` (Hot Reload rapide)

Le CLI `gox dev` agit comme un **reverse-proxy** devant `.gox/dev-server`. Pendant le swap du binaire (~200 ms), le proxy met les requêtes en attente au lieu de renvoyer `Connection refused`.

| Modification | Pipeline déclenché | Temps cible |
| :--- | :--- | :--- |
| **CSS ou expression `@js(...)` seule** | **0 build Go** — `esbuild` en mémoire + push WebSocket (HMR) | **~5 – 15 ms** |
| **Logique Go ou HTML dans un `.gox`** | Transpilation du seul `.gox` modifié → `go build -gcflags="-N -l"` (cache incrémental par package) → swap binaire + morph DOM via WebSocket | **~150 – 350 ms** |

*(Note : ne pas utiliser les `plugin` Go `.so` pour le hot-reload car ils ne sont pas déchargeables en RAM et cassent sur Windows. Le cache incrémental natif de Go par package est fiable et déjà très rapide.)*

### Workflow `gox build` (Production)

- **Mode par défaut (`gox build`)** : compile un **binaire unique** contenant le serveur Go, les templates compilés (écriture directe dans `io.Writer`) et les micro-assets JS/CSS embarqués via `//go:embed` (avec code-splitting par route/îlot).
- **Mode gros projets (`gox build --cdn`)** : compile le binaire Go et exporte les assets statiques dans `dist/` pour un déploiement derrière un CDN / Nginx.

### Runtime Client (Navigateur)

Un micro-script (~3 à 5 Ko minifié/gzippé) chargé automatiquement :
- Maintient la connexion **WebSocket** avec l'instance du composant Go.
- Envoie les événements (`onSubmit`, `onClick`) et applique les **patchs DOM** (morphing léger).
- Exécute les instructions **`@js(...)`** envoyées par Go et renvoie la valeur de retour si Go l'attend (`newTitle := @js(...)`).
- Garde la saisie locale dans les `<input bind={...}>` pour éviter un aller-retour réseau à chaque frappe (synchronisation au `onSubmit` ou sur événement ciblé).

---

## 5. Plan d'action — Prototype de validation (1 semaine)

L'objectif n'est **pas** de tout construire, mais de prouver le concept avec un prototype fonctionnel et une vidéo de démo de 45–60 secondes pour tester la réaction de la communauté Go.

- [ ] **Jour 1 — Parseur `.gox` & `_mod.gox`**
  - Lire `_mod.gox` et résoudre les imports `from "..." use { ... }`.
  - Parser la structure `mod`, `import (...)`, `export component`, `state`, `@js(...)` et le bloc `return (...)` HTML.
- [ ] **Jour 2 — Compilateur `.gox` → `.go`**
  - Générer le code Go dans `.gox/gen/` (rendu HTML dans un `bytes.Buffer` / `io.Writer`).
  - Transformer `state` en structure réactive déclenchant un re-render ciblé.
- [ ] **Jour 3 — Pont Temps Réel & Micro-runtime JS**
  - Serveur HTTP + WebSocket en Go.
  - Micro-runtime JS (~3 Ko) : capture d'événements (`onClick`, `onSubmit`, `bind`) + morphing DOM léger.
- [ ] **Jour 4 — Switch `@js(...)` & `$var`**
  - Sérialisation JSON des variables `$var` vers le client.
  - Canal d'exécution `@js(...)` avec attente synchrone côté Go quand une valeur de retour est assignée (`res := @js(...)`).
- [ ] **Jour 5 — CLI `gox dev` & `gox build`**
  - File watcher + recompilation incrémentale + reverse-proxy sans coupure + reload navigateur.
  - Commande `gox build` produisant 1 binaire autonome (`//go:embed`).
- [ ] **Jour 6 — App Vitrine (`TaskBoard.gox`)**
  - Construire une démo propre (liste de tâches persistée en mémoire/SQLite, ajout, renommage via `@js(window.prompt(...))`, copie clipboard, scroll).
  - Mesurer la taille du binaire, la RAM utilisée (~15–20 Mo) et la vitesse de reload.
- [ ] **Jour 7 — Vidéo & Validation Communauté**
  - Enregistrer une démo courte (45–60s) : code `.gox` à gauche, navigateur + métriques RAM/binaire à droite.
  - Publier sur `r/golang`, X/Twitter et GitHub pour jauger l'engouement avant d'investir dans la V1.

---

## 6. Points de vigilance pour la V1 (si le POC est validé)

1. **Support IDE (Priorité #1 après le POC)** : extension VS Code (coloration syntaxique TextMate) + serveur LSP wrappant `gopls` (comme `templ`) pour avoir l'autocomplétion Go dans les `.gox`.
2. **Sécurité par défaut** : échappement HTML automatique dans `{expr}` (anti-XSS), validation stricte des retours `@js(...)` (traités comme des entrées utilisateur non fiables).
3. **Gestion de la latence** : garder les interactions purement visuelles en local (`@js(...)`, `bind` buffered) et limiter les allers-retours WebSocket aux vraies actions métier.
4. **Concurrence & Cycle de vie** : nettoyage automatique des sessions WebSocket/états en RAM lorsqu'un onglet se ferme (TTL + heartbeat).
