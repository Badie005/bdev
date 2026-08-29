# B.DEV — Developer Workstation CLI (Go Engine)

B.DEV est un environnement en ligne de commande (CLI) écrit en Go, conçu pour automatiser les workflows de développement, gérer les espaces de travail multi-projets, sécuriser des variables d'environnement chiffrées et orchestrer des tâches complexes via des agents locaux.

---

## 1. Fonctionnalités Principales

* **Gestionnaire de Projets & Workspaces (`bdev projects`)** :
  * Détection automatique des types de projets (Node.js, Go, Rust, Python, Laravel, Angular).
  * Analyse des métadonnées de santé, dépendances et arborescences.
* **Opérations Git Avancées (`bdev git`)** :
  * Visualisation enrichie de l'état du dépôt et de l'historique des commits.
  * Synchronisation et gestion de branches multi-remotes.
* **Coffre-fort Chiffré (`bdev secrets`)** :
  * Stockage sécurisé des clés d'API et variables d'environnement sensibles.
  * Chiffrement local en AES-256-GCM avec dérivation de clé PBKDF2.
* **Exécution Parallèle Multi-Dépôts (`bdev multi`)** :
  * Lancement simultané de commandes shell sur plusieurs répertoires projets avec capture de logs isolée.
* **Moteur de Workflows (`bdev workflow`)** :
  * Définition et exécution de pipelines d'automatisation (build, test, lint, deploy) via des manifests déclaratifs.
* **Intégration IA Locale (`bdev ai`)** :
  * Connexion native aux modèles locaux (Ollama / LLMs) pour la revue de code et l'assistance technique.
* **Mode REPL Interactif** :
  * Console interactive avec auto-complétion contextuelle au lancement de `bdev` sans arguments.

---

## 2. Installation & Compilation

### Prérequis
* Go 1.23 ou supérieur
* Git

### Compilation depuis les sources
```bash
git clone https://github.com/Badie005/bdev.git
cd bdev

# Compilation du binaire natif
go build -ldflags="-s -w" -o bin/bdev main.go

# Installation globale dans $GOPATH/bin
go install .
```

---

## 3. Utilisation

```bash
# Lancer le mode interactif REPL
bdev

# Lister et analyser tous les projets du workspace
bdev projects list
bdev projects scan ~/Dev

# Visualiser l'état Git enrichi
bdev git status

# Gérer les secrets chiffrés
bdev secrets set GITHUB_TOKEN <token>
bdev secrets get GITHUB_TOKEN

# Exécuter une commande sur l'ensemble des dépôts d'un groupe
bdev multi exec --group backend "go test ./..."

# Lancer un workflow prédéfini
bdev workflow run test-all
```

---

## 4. Architecture du Code

```
bdev/
├── main.go               # Point d'entrée de l'application
├── go.mod / go.sum       # Dépendances Go
├── internal/
│   ├── cmd/              # Définitions des commandes Cobra (root, git, projects, etc.)
│   ├── core/             # Logique métier (config, git, runner, vault, projects)
│   └── ai/               # Moteur d'agents et adaptateur Ollama
├── pkg/
│   └── ui/               # Composants TUI et thèmes graphiques
├── scripts/              # Utilitaires système et maintenance
└── templates/            # Gabarits de scaffolding (Next.js, Laravel, Python, Angular)
```

---

## 5. Tests

L'ensemble des modules du noyau intègre une suite de tests unitaires :

```bash
go test -v -race ./...
```

---

## 6. Licence

Ce projet est distribué sous licence **GNU Affero General Public License v3.0 (GNU AGPL v3)**.  
Consultez le fichier [LICENSE](LICENSE) pour les termes complets.

```
Copyright (C) 2026 Badie005 (Abdelbadie Khoubiza)
```
