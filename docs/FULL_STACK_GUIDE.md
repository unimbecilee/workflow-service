# Workflow Service - Guide Complet Full Stack

## 🎯 VUE D'ENSEMBLE

Application complète de gestion de workflows avec :
- **Backend** : Go + gRPC (port 50051)
- **Frontend** : React + TypeScript + TailwindCSS (port 5173 en dev)
- **Production** : Nginx reverse proxy (port 8080 - point d'entrée unique)
- **Database** : PostgreSQL (port 5432)

---

## 🚀 DÉMARRAGE RAPIDE

### Option 1 : Développement (Recommandé pour développer)

```bash
# 1. Initialiser le projet (première fois uniquement)
make -f Makefile.full init

# 2. Démarrer PostgreSQL
docker-compose up -d postgres

# 3. Exécuter les migrations
make migrate-up

# 4. Terminal 1 : Démarrer le backend
make dev-backend

# 5. Terminal 2 : Démarrer le frontend
make dev-frontend
```

**Accès :**
- Frontend : http://localhost:5173
- Backend gRPC : localhost:50051

### Option 2 : Production (Tout sur un port)

```bash
# Build et déployer tout
make -f Makefile.full deploy

# OU manuellement
make -f Makefile.full build-ui
docker-compose up -d
```

**Accès :**
- **Application complète : http://localhost:8080** ✅

---

## 📋 PRÉREQUIS

### Système
- Go 1.21+
- Node.js 18+
- Docker & Docker Compose
- Protocol Buffers compiler (protoc)

### Installation des outils

```bash
# Fedora/RHEL
sudo dnf install protobuf-compiler

# Ubuntu/Debian
sudo apt-get install protobuf-compiler

# Vérifier
protoc --version
go version
node --version
docker --version
```

---

## 🏗️ ARCHITECTURE

```
┌─────────────────────────────────────────────────────────┐
│                    Port 8080 (Production)               │
│                         Nginx                           │
│  ┌──────────────────────────────────────────────────┐  │
│  │  /          → Frontend (React)                   │  │
│  │  /api/*     → Backend (gRPC)                     │  │
│  └──────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
           │                              │
           ▼                              ▼
    ┌─────────────┐              ┌──────────────┐
    │  Frontend   │              │   Backend    │
    │  React UI   │              │   Go gRPC    │
    │  Port 5173  │              │  Port 50051  │
    └─────────────┘              └──────────────┘
                                         │
                                         ▼
                                  ┌─────────────┐
                                  │ PostgreSQL  │
                                  │  Port 5432  │
                                  └─────────────┘
```

---

## 📁 STRUCTURE DU PROJET

```
workflow-service/
├── cmd/
│   ├── server/main.go          # Backend entry point
│   └── migrate/main.go         # Migration tool
├── internal/
│   ├── config/                 # Configuration
│   ├── domain/                 # Domain entities
│   ├── engine/                 # Workflow engine
│   ├── repository/             # Database layer
│   ├── grpc/                   # gRPC server & handlers
│   └── database/               # DB connection & migrations
├── pkg/proto/workflow/v1/      # Protocol Buffers
├── web/                        # Frontend React
│   ├── src/
│   │   ├── api/               # API client
│   │   ├── components/        # React components
│   │   ├── pages/             # Pages
│   │   ├── types/             # TypeScript types
│   │   └── lib/               # Utilities
│   ├── package.json
│   └── vite.config.ts
├── nginx/
│   └── nginx.conf             # Reverse proxy config
├── docker-compose.yml         # Full stack deployment
├── Makefile.full              # All commands
└── README.md
```

---

## 🔧 COMMANDES DISPONIBLES

### Setup Initial
```bash
make -f Makefile.full init          # Première installation complète
make -f Makefile.full setup         # Installer outils Go
make -f Makefile.full install-ui    # Installer dépendances UI
make -f Makefile.full proto         # Générer Protocol Buffers
```

### Développement
```bash
make -f Makefile.full dev-backend   # Backend sur :50051
make -f Makefile.full dev-frontend  # Frontend sur :5173
make migrate-up                     # Migrations DB
make migrate-down                   # Rollback migrations
```

### Production
```bash
make -f Makefile.full build-ui      # Build UI production
make -f Makefile.full deploy        # Déploiement complet
make -f Makefile.full docker-up     # Démarrer services
make -f Makefile.full docker-down   # Arrêter services
make -f Makefile.full logs          # Voir les logs
```

### Tests & Qualité
```bash
make test                           # Tests Go
make -f Makefile.full coverage      # Couverture de tests
make -f Makefile.full fmt           # Formater le code
```

### Utilitaires
```bash
make -f Makefile.full build         # Build binaries
make -f Makefile.full clean         # Nettoyer
make -f Makefile.full help          # Aide
```

---

## 🎨 FONCTIONNALITÉS UI

### Pages Implémentées

1. **Dashboard** (`/dashboard`)
   - Vue d'ensemble des workflows
   - Statistiques en temps réel
   - État du système

2. **Liste des Workflows** (`/workflows`)
   - Affichage de tous les workflows
   - Recherche et filtres
   - Actions rapides (Edit, Execute)

3. **Designer de Workflow** (`/workflows/:id`)
   - Création/édition visuelle (structure prête pour React Flow)
   - Configuration des propriétés
   - Gestion des places et transitions

4. **Exécution** (`/execution`)
   - Exécuter des transitions
   - Voir l'état actuel (marking)
   - Historique des transitions

### Composants UI

- **Layout** : Sidebar avec navigation
- **Button** : Variants (default, outline, destructive, etc.)
- **Card** : Conteneur avec header/content/footer
- **Input** : Champs de saisie stylisés
- **Label** : Étiquettes de formulaire
- **Dialog** : Modales

---

## 🔌 API BACKEND

### Endpoints gRPC

**Workflow Management**
- `CreateWorkflow` - Créer un workflow
- `GetWorkflow` - Récupérer un workflow
- `ListWorkflows` - Lister tous les workflows
- `UpdateWorkflow` - Mettre à jour un workflow
- `DeleteWorkflow` - Supprimer un workflow

**Place Management**
- `AddPlace` - Ajouter une place
- `UpdatePlace` - Mettre à jour une place
- `DeletePlace` - Supprimer une place

**Transition Management**
- `AddTransition` - Ajouter une transition
- `UpdateTransition` - Mettre à jour une transition
- `DeleteTransition` - Supprimer une transition

**Guard Management**
- `AddGuard` - Ajouter un guard
- `DeleteGuard` - Supprimer un guard

**Runtime Execution**
- `ApplyTransition` - Exécuter une transition
- `CanTransition` - Vérifier si transition possible
- `GetMarking` - Obtenir l'état actuel
- `GetEnabledTransitions` - Obtenir transitions disponibles

---

## 🐳 DOCKER COMPOSE

### Services

1. **postgres** - Base de données
   - Port: 5432
   - User: workflow
   - DB: workflow

2. **workflow-service** - Backend Go
   - Port: 50051
   - gRPC API

3. **workflow-ui** - Frontend React
   - Port: 5173 (dev)
   - Build production servi par Nginx

4. **nginx** - Reverse Proxy
   - Port: 8080
   - Route `/` → Frontend
   - Route `/api/*` → Backend

### Commandes Docker

```bash
# Démarrer tout
docker-compose up -d

# Voir les logs
docker-compose logs -f

# Arrêter tout
docker-compose down

# Rebuild
docker-compose build

# Nettoyer volumes
docker-compose down -v
```

---

## 🧪 TESTS

### Backend
```bash
# Tests unitaires
go test ./...

# Tests avec couverture
make test
make coverage
```

### Frontend
```bash
cd web
npm test
```

---

## 🔍 TROUBLESHOOTING

### Backend ne démarre pas
```bash
# Vérifier PostgreSQL
docker-compose ps postgres

# Voir les logs
docker-compose logs workflow-service

# Vérifier migrations
go run cmd/migrate/main.go up
```

### Frontend ne compile pas
```bash
cd web

# Réinstaller dépendances
rm -rf node_modules package-lock.json
npm install

# Vérifier la compilation
npm run build
```

### Port 8080 déjà utilisé
```bash
# Trouver le processus
sudo lsof -i :8080

# Changer le port dans docker-compose.yml
ports:
  - "8081:8080"  # Utiliser 8081 au lieu de 8080
```

### Erreurs de connexion API
```bash
# Vérifier que le backend est accessible
grpcurl -plaintext localhost:50051 list

# Vérifier le proxy Vite (dev)
# Voir web/vite.config.ts

# Vérifier Nginx (prod)
# Voir nginx/nginx.conf
```

---

## 📊 ÉTAT D'IMPLÉMENTATION

### ✅ Complété (70%)

- Backend Go complet (100%)
- Base de données et migrations (100%)
- API gRPC (100%)
- Frontend structure (60%)
- Pages principales (80%)
- Composants UI de base (50%)
- Docker Compose (100%)
- Nginx reverse proxy (100%)

### 🚧 En cours (30%)

- Workflow Designer visuel (React Flow)
- Composants UI avancés
- Guards editor
- Listeners configuration
- Tests frontend
- Monitoring dashboard

---

## 🎯 PROCHAINES ÉTAPES

1. **Tester la compilation frontend**
   ```bash
   cd web && npm run build
   ```

2. **Démarrer en mode développement**
   ```bash
   make -f Makefile.full dev-backend  # Terminal 1
   make -f Makefile.full dev-frontend # Terminal 2
   ```

3. **Implémenter React Flow Designer**
   - Drag & drop visuel
   - Connexions entre places
   - Édition inline

4. **Ajouter fonctionnalités avancées**
   - Guards avec expression builder
   - Listeners (webhook, email)
   - Monitoring temps réel

5. **Tests et optimisation**
   - Tests unitaires frontend
   - Tests d'intégration
   - Performance optimization

---

## 📚 DOCUMENTATION

- **README.md** - Vue d'ensemble
- **SETUP_GUIDE.md** - Guide backend
- **WEB_UI_STATUS.md** - État UI
- **CORRECTIONS.md** - Historique corrections
- **FULL_STACK_GUIDE.md** - Ce document

---

## ✅ CHECKLIST DE DÉMARRAGE

- [ ] Installer prérequis (Go, Node, Docker, protoc)
- [ ] Cloner le projet
- [ ] `make -f Makefile.full init`
- [ ] `docker-compose up -d postgres`
- [ ] `make migrate-up`
- [ ] `make dev-backend` (Terminal 1)
- [ ] `make dev-frontend` (Terminal 2)
- [ ] Ouvrir http://localhost:5173
- [ ] Créer un workflow de test
- [ ] Tester l'exécution

---

## 🎉 SUCCÈS !

Si tout fonctionne, vous devriez voir :
- ✅ Backend sur http://localhost:50051
- ✅ Frontend sur http://localhost:5173
- ✅ Production sur http://localhost:8080

**L'application est prête à être utilisée !** 🚀
