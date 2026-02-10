# 🚀 Démarrage Rapide - Workflow Service

## ⚡ EN 3 MINUTES

### Option 1 : Développement (Recommandé)

```bash
# 1. Démarrer PostgreSQL
cd /home/unimbecile/Dev/workflow-service
docker-compose up -d postgres

# 2. Attendre que PostgreSQL soit prêt
sleep 5

# 3. Exécuter les migrations
go run cmd/migrate/main.go up

# 4. Terminal 1 : Démarrer le backend
go run cmd/server/main.go

# 5. Terminal 2 : Démarrer le frontend (dans un nouveau terminal)
cd web
npm run dev
```

**✅ Accès :**
- Frontend : http://localhost:5173
- Backend : localhost:50051

### Option 2 : Production (1 commande)

```bash
cd /home/unimbecile/Dev/workflow-service

# Build et déployer
npm run build --prefix web
docker-compose up -d
```

**✅ Accès :**
- Application complète : http://localhost:8080

---

## 🎯 TESTER L'APPLICATION

### 1. Ouvrir le Dashboard
Aller sur http://localhost:5173/dashboard

### 2. Créer un Workflow
1. Cliquer sur "Workflows" dans la sidebar
2. Cliquer sur "New Workflow"
3. Remplir le formulaire
4. Sauvegarder

### 3. Tester avec grpcurl

```bash
# Installer grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Lister les services
grpcurl -plaintext localhost:50051 list

# Créer un workflow
grpcurl -plaintext -d '{
  "code": "test_workflow",
  "name": "Test Workflow",
  "type": "state_machine",
  "initial_place": "draft"
}' localhost:50051 workflow.v1.WorkflowService/CreateWorkflow
```

---

## 📊 VÉRIFIER QUE TOUT FONCTIONNE

```bash
# Backend
curl -v http://localhost:50051 2>&1 | grep "HTTP"

# Frontend
curl -s http://localhost:5173 | grep "Workflow"

# PostgreSQL
docker-compose exec postgres psql -U workflow -d workflow -c "\dt workflow.*"
```

---

## 🐛 PROBLÈMES COURANTS

### Port déjà utilisé
```bash
# Trouver le processus
sudo lsof -i :5173
sudo lsof -i :50051

# Tuer le processus
kill -9 <PID>
```

### PostgreSQL ne démarre pas
```bash
# Nettoyer et redémarrer
docker-compose down -v
docker-compose up -d postgres
```

### Frontend ne compile pas
```bash
cd web
rm -rf node_modules package-lock.json
npm install
npm run dev
```

---

## 📚 DOCUMENTATION COMPLÈTE

- **FULL_STACK_GUIDE.md** - Guide complet
- **PROJECT_STATUS.md** - État du projet
- **SETUP_GUIDE.md** - Configuration détaillée

---

## ✅ SUCCÈS !

Si tout fonctionne, vous devriez voir :
- ✅ Dashboard avec statistiques
- ✅ Liste des workflows
- ✅ Navigation fluide
- ✅ Design professionnel

**L'application est prête ! 🎉**
