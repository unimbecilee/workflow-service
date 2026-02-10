# Workflow Manager UI

Interface utilisateur professionnelle pour la gestion de workflows.

## 🎨 Stack Technique

- **React 18** + **TypeScript** - Framework moderne
- **Vite** - Build ultra-rapide
- **TailwindCSS** - Styling moderne et responsive
- **shadcn/ui** - Composants UI professionnels
- **React Flow** - Designer visuel de workflows
- **Lucide React** - Icônes modernes
- **React Query** - Gestion état serveur
- **React Router** - Navigation

## 🚀 Installation

```bash
# Installer les dépendances
npm install

# Ajouter tailwindcss-animate
npm install -D tailwindcss-animate

# Démarrer en développement
npm run dev
```

## 📁 Structure

```
src/
├── api/              # Client API pour backend gRPC
├── components/
│   ├── layout/       # Layout principal
│   ├── ui/           # Composants UI réutilisables
│   └── workflow/     # Composants spécifiques workflows
├── pages/            # Pages principales
├── lib/              # Utilitaires
├── types/            # Types TypeScript
└── hooks/            # Hooks React personnalisés
```

## 🎯 Fonctionnalités

### ✅ Implémenté
- Configuration de base (Vite, TypeScript, TailwindCSS)
- Types TypeScript complets
- Client API pour backend
- Layout avec navigation
- Composants UI de base (Button, Card)

### 🚧 En cours
- Dashboard avec statistiques
- Liste des workflows avec recherche/filtres
- Designer visuel de workflows (React Flow)
- Éditeur de places et transitions
- Éditeur de guards avec builder d'expressions
- Interface d'exécution de workflows
- Monitoring et historique

## 🔧 Configuration

Le frontend se connecte au backend via proxy Vite :
- Développement : `http://localhost:5173` → Backend sur `:50051`
- Production : Nginx reverse proxy sur port `8080`

## 📝 TODO

1. Installer les dépendances manquantes
2. Créer les pages principales :
   - Dashboard
   - WorkflowList
   - WorkflowDesigner (React Flow)
   - WorkflowExecution
3. Créer les composants UI manquants
4. Implémenter les hooks React Query
5. Tester l'intégration avec le backend
