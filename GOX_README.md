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

### Règles de frontière : les 3 ponts `@` de GoX

Le symbole `@` n'existe pas dans la grammaire Go → **zéro conflit de syntaxe** et repère visuel immédiat. GoX unifie toutes les frontières autour de 3 directives compilées par **Vex** :

- **`@go(...)`** *(ou `{@go(...)}`)* : exécute n'importe quel code Go natif dans la vue HTML (`for`, `if/else`, `switch`, variables locales…) sans réinventer la syntaxe Go — validé directement par le compilateur Go.
- **`@js(...)`** / **`@js[T](...)`** : pont ponctuel vers le navigateur.
  - Exécution simple : `@js(navigator.clipboard.writeText($title))`
  - Exécution typée avec valeur de retour vers Go : `name := @js[string](window.prompt("Nom :", $current))`
  - Interaction 100% locale dans le HTML (zéro aller-retour serveur) : `onClick={@js(window.scrollTo(0, 0))}`
- **`@style(...)`** : CSS embarqué directement dans le fichier `.gox` (top-level ou dans le composant), collecté automatiquement par **Vex** et injecté dans `<head>`.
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

## 3.5. Système de Styling (4 niveaux)

GoX combine la liberté du CSS natif avec le confort typé façon Flutter :

1. **Package natif `gox/styles` (structs Go typées façon Flutter)** :
   ```go
   import (
       "gox/styles"
   )

   cardStyle := styles.Style{
       Bg:      styles.Colors.White,
       Padding: styles.EdgeAll(styles.Px(20)),
       Radius:  styles.Px(12),
       Border:  styles.Border(1, styles.Colors.Gray200),
   }
   dangerCard := cardStyle.Merge(styles.Style{Bg: styles.Colors.Red600, Color: styles.Colors.White})
   ```
   `styles.Style` implémente `fmt.Stringer` et s'utilise directement dans le HTML : `<div style={cardStyle}>...</div>`.
   *(Helpers inclus : `Px`, `Rem`, `Pct`, `EdgeAll`, `EdgeXY`, `Border`, `Colors`, `.Merge(...)`.)*
2. **Blocs `@style(...)`** directement dans un `.gox` (top-level ou dans le composant) :
   ```go
   @style(
       .container {
           max-width: 600px;
           margin: 2rem auto;
           padding: 2rem;
           border-radius: 10px;
           background: #fff;
           box-shadow: 0 0 15px rgba(0, 0, 0, 0.1);
       }
   )
   ```
3. **CSS globaux** via `from "css" use "global.css"` *(alias `_mod.gox`, `import (...)` étant strictement réservé à Go)* : inlinés automatiquement par **Vex**.
4. **Attributs HTML `class="..."` natifs** : conservés tels quels (compatible CSS classique ou Tailwind).

---

## 4. Architecture technique (Compilateur **Vex**, Dev & Prod)

### Structure d'un projet GoX (zéro boilerplate)

```text
mon-projet/
├── _mod.gox          # (optionnel, ou _mods.gox) Alias de dossiers
├── go.mod            # (optionnel) Pour tes packages Go locaux & dépendances tierces
├── core/
│   └── App.gox       # Point d'entrée de l'app (zéro main.go à écrire !)
├── services/         # Logique backend Go pure (DB, auth, etc.)
└── .gox/             # Dossier caché (gitignored) géré par Vex & gox dev
    ├── go.mod        # Auto-généré (hérite automatiquement de ton go.mod racine)
    ├── main.go       # Auto-généré (monte core/App.gox)
    ├── gen/          # Fichiers *_gox.go générés par Vex (découpés par package)
    └── dev-server    # Binaire dev courant (remplacé à chaud par gox dev)
```

> **Zéro Node.js même en développement :** **Vex** (compilateur `.gox → .go`), le serveur WebSocket RFC 6455 et le CLI `gox` sont 100% en Go standard (zéro dépendance externe).

### Workflow `gox dev` (Hot Reload + Error Overlay)

Le CLI `gox dev` agit comme un **reverse-proxy** devant `.gox/dev-server`. Pendant le swap du binaire (~200–350 ms), le proxy met les requêtes en attente au lieu de renvoyer `Connection refused`.

- **CLI coloré** : bannière Vite-style, logs `↻ Changed`, `✓ Ready` avec timings Vex + Go, erreurs encadrées en rouge.
- **Error Overlay navigateur** : en cas d'erreur de parse **Vex** ou de compilation Go, un overlay sombre s'affiche directement dans l'onglet ouvert (façon Vite/React) et **recharge automatiquement** l'application dès que le fichier est corrigé.

### Workflow `gox build` (Production)

- **`gox build`** : transpile les `.gox` avec **Vex** et produit un **binaire unique natif** (`-trimpath -ldflags="-s -w"`, ~6,5 Mo pour une app complète) contenant le serveur Go, les templates compilés (écriture directe dans `io.Writer`) et le micro-runtime JS/CSS embarqué via `//go:embed`.

### Runtime Client (Navigateur)

Un micro-script (~3 Ko) embarqué via `//go:embed` :
- Maintient la connexion **WebSocket** avec l'instance du composant Go.
- Envoie les événements (`onSubmit`, `onClick`) et applique les **patchs DOM** (morphing léger sans perte de focus).
- Exécute les instructions **`@js(...)`** envoyées par Go et renvoie la valeur de retour si Go l'attend (`newTitle := @js[string](...)`).
- Garde la saisie locale dans les `<input bind={...}>` pour éviter un aller-retour réseau à chaque frappe (synchronisation au `onSubmit` / événement).

---

## 5. Plan d'action — Prototype de validation (1 semaine)

L'objectif n'est **pas** de tout construire, mais de prouver le concept avec un prototype fonctionnel et une vidéo de démo de 45–60 secondes pour tester la réaction de la communauté Go.

- [x] **Jour 1 — Parseur `.gox` & `_mod.gox` / `_mods.gox`**
  - Lire `_mod.gox` / `_mods.gox` et résoudre les imports `from "..." use { ... }`.
  - Parser `mod`, `import (...)`, `export component`, `state`, `@go(...)`, `@js(...)`, `@style(...)` et `return (...)`.
  - Extension VS Code TextMate (`gox_ext.vsix`) prête.
- [x] **Jour 2 — Compilateur Vex (`.gox` → `.go`)**
  - Générer le code Go formaté dans `.gox/gen/` (rendu HTML dans `io.Writer` avec échappement XSS auto).
  - Architecture par closure préservant l'inférence de type Go sur `state` + raccourcis `gox/styles`, `gox/runtime`, `gox/server`.
- [x] **Jour 3 — Pont Temps Réel & Micro-runtime JS**
  - Serveur HTTP SSR + WebSocket RFC 6455 (0 dépendance).
  - Micro-runtime JS (~3 Ko) : capture d'événements (`onClick`, `onSubmit`, `bind`) + morphing DOM léger.
- [x] **Jour 4 — Switch `@js(...)` & `$var` + Styling**
  - Sérialisation JSON des variables `$var` vers le client + canal synchrone `@js[T](...)` avec annulation sur déconnexion.
  - Styling en 4 niveaux : `pkg/styles` (Flutter-style), `@style(...)`, `.css` globaux, `class="..."`.
- [x] **Jour 5 — CLI `gox dev` & `gox build`**
  - File watcher + recompilation incrémentale (cache SHA-256) + reverse-proxy sans coupure + CLI coloré + Error Overlay navigateur.
  - Architecture zéro boilerplate (`core/App.gox`, `go.mod` optionnel, `.gox/` caché) et `gox build` (~6,5 Mo).
- [x] **Jour 6 — App Vitrine (`examples/taskboard/`)**
  - Démo complète (`core/App.gox` + `services/store.go` persisté dans `tasks.json`) : ajout, toggle, filtres (`@go(...)`), renommage via `@js[string](window.prompt(...))`, copie clipboard, thème sombre et scroll 100% client.
  - **Métriques mesurées** : binaire unique **6,53 Mo**, RAM réelle **11,63 Mo** (`VmRSS` après SSR), transpilation **Vex 3 ms**, build incrémental Go **66 ms**.
- [ ] **Jour 7 — Vidéo & Validation Communauté**
  - Enregistrer une démo courte (45–60s) : code `.gox` à gauche, navigateur + métriques RAM/binaire à droite.
  - Publier sur `r/golang`, X/Twitter et GitHub pour jauger l'engouement avant d'investir dans la V1.

---

## 6. Points de vigilance pour la V1 (si le POC est validé)

1. **Support IDE (Priorité #1 après le POC)** : extension VS Code (coloration syntaxique TextMate) + serveur LSP wrappant `gopls` (comme `templ`) pour avoir l'autocomplétion Go dans les `.gox`.
2. **Sécurité par défaut** : échappement HTML automatique dans `{expr}` (anti-XSS), validation stricte des retours `@js(...)` (traités comme des entrées utilisateur non fiables).
3. **Gestion de la latence & Diffing ciblé** : garder les interactions purement visuelles en local (`@js(...)`, `bind` buffered), limiter les allers-retours WebSocket aux vraies actions métier, et passer en V1 d'un patch `#gox-root` complet à un **patch par sous-arbre de composant** (ou diff binaire) pour les grandes pages.
4. **Concurrence, Cycle de vie & Réconciliation** : nettoyage automatique des sessions WebSocket/états en RAM lorsqu'un onglet se ferme (TTL + heartbeat), et mémorisation des instances de composants enfants par clé/position dans `Context` pour préserver leur `state` local sans ré-exécution inutile à chaque re-render du parent.
