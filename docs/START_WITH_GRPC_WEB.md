# 🚀 Démarrage avec gRPC-Web + Envoy

## 📋 Architecture Production-Ready

```
Frontend (5173) → Vite Proxy → Envoy (8080) → Backend gRPC (50051) → PostgreSQL (5433)
```

**Composants :**
- **Frontend** : React + TypeScript + Vite (port 5173)
- **Envoy** : Proxy gRPC-Web (port 8080)
- **Backend** : Go + gRPC (port 50051)
- **PostgreSQL** : Base de données (port 5433)

---

## 🔧 ÉTAPE 1 : Installation des Dépendances Frontend

```bash
cd /home/unimbecile/Dev/workflow-service/web
npm install grpc-web google-protobuf
```

---

## 🚀 ÉTAPE 2 : Démarrer avec Docker Compose

### Option A : Tout avec Docker (Recommandé pour Production)

```bash
cd /home/unimbecile/Dev/workflow-service

# Démarrer tous les services
docker-compose up -d

# Vérifier les services
docker-compose ps
```

**Services démarrés :**
- PostgreSQL (5433)
- Backend gRPC (50051)
- Envoy Proxy (8080)
- Frontend UI (5173)
- Nginx (8081)

**Accès :**
- Frontend : http://localhost:5173
- API via Envoy : http://localhost:8080
- Admin Envoy : http://localhost:9901

### Option B : Mode Développement (Backend + Envoy en Docker, Frontend en local)

```bash
# Terminal 1 : Démarrer PostgreSQL + Backend + Envoy
cd /home/unimbecile/Dev/workflow-service
docker-compose up -d postgres workflow-service envoy

# Attendre que les services démarrent
sleep 5

# Terminal 2 : Démarrer le frontend en mode dev
cd web
npm run dev
```

**Accès :**
- Frontend : http://localhost:5173
- Envoy : http://localhost:8080

---

## 🔍 ÉTAPE 3 : Vérifier que Tout Fonctionne

### Vérifier Envoy

```bash
# Vérifier qu'Envoy est démarré
curl http://localhost:9901/stats

# Tester la connexion gRPC via Envoy
curl -X POST http://localhost:8080/workflow.v1.WorkflowService/ListWorkflows \
  -H "Content-Type: application/grpc-web+proto" \
  -H "X-Grpc-Web: 1"
```

### Vérifier le Backend

```bash
# Avec grpcurl
grpcurl -plaintext localhost:50051 list

# Créer un workflow de test
grpcurl -plaintext -d '{
  "code": "test_workflow",
  "name": "Test Workflow",
  "type": "state_machine",
  "initial_place": "draft"
}' localhost:50051 workflow.v1.WorkflowService/CreateWorkflow
```

### Vérifier le Frontend

1. Ouvrir http://localhost:5173
2. Aller sur "Workflows"
3. Cliquer sur "New Workflow"
4. Remplir le formulaire
5. Cliquer sur "Save"
6. Vérifier que le workflow est créé en base de données

---

## 📝 ÉTAPE 4 : Configuration Actuelle

### Envoy Configuration (`envoy/envoy.yaml`)

✅ **Créé** - Configure le proxy gRPC-Web
- Écoute sur port 8080
- Proxy vers backend:50051
- Support CORS
- Admin sur port 9901

### Docker Compose

✅ **Mis à jour** - Inclut Envoy
```yaml
envoy:
  image: envoyproxy/envoy:v1.28-latest
  ports:
    - "8080:8080"
    - "9901:9901"
```

### Vite Config

✅ **Mis à jour** - Proxy vers Envoy
```typescript
proxy: {
  '/workflow.v1.WorkflowService': {
    target: 'http://localhost:8080',
    changeOrigin: true,
  },
}
```

### Package.json

✅ **Mis à jour** - Dépendances gRPC-Web
```json
"grpc-web": "^1.5.0",
"google-protobuf": "^3.21.2"
```

---

## 🎯 PROCHAINES ÉTAPES

### 1. Installer les Dépendances

```bash
cd /home/unimbecile/Dev/workflow-service/web
npm install
```

### 2. Démarrer Envoy

```bash
cd /home/unimbecile/Dev/workflow-service
docker-compose up -d envoy
```

### 3. Redémarrer le Frontend

```bash
# Arrêter le frontend actuel
pkill -f "vite"

# Redémarrer
cd web
npm run dev
```

### 4. Tester l'Intégration

Ouvrir http://localhost:5173 et créer un workflow !

---

## 🔧 COMMANDES UTILES

### Logs

```bash
# Envoy logs
docker logs -f workflow-envoy

# Backend logs
docker logs -f workflow-service

# Frontend logs (si démarré avec npm run dev)
# Visible dans le terminal
```

### Redémarrer les Services

```bash
# Redémarrer Envoy
docker-compose restart envoy

# Redémarrer Backend
docker-compose restart workflow-service

# Redémarrer tout
docker-compose restart
```

### Arrêter les Services

```bash
# Arrêter tout
docker-compose down

# Arrêter et supprimer les volumes
docker-compose down -v
```

---

## 🐛 TROUBLESHOOTING

### Erreur : "Connection refused" sur port 8080

**Solution :**
```bash
# Vérifier qu'Envoy est démarré
docker ps | grep envoy

# Redémarrer Envoy
docker-compose up -d envoy

# Vérifier les logs
docker logs workflow-envoy
```

### Erreur : "gRPC error" dans le frontend

**Solution :**
```bash
# Vérifier que le backend est accessible via Envoy
curl http://localhost:8080/

# Vérifier la configuration Envoy
docker exec workflow-envoy cat /etc/envoy/envoy.yaml
```

### Erreur : "CORS policy" dans le navigateur

**Solution :**
La configuration Envoy inclut déjà CORS. Vérifier que :
1. Envoy est démarré
2. Le frontend utilise le bon port (8080)
3. Les headers CORS sont corrects dans `envoy.yaml`

---

## 📊 ARCHITECTURE DÉTAILLÉE

### Flux de Requête

1. **Frontend** (React) → Appel API
2. **Vite Proxy** → Forward vers Envoy
3. **Envoy** (8080) → Convertit HTTP → gRPC
4. **Backend** (50051) → Traite la requête gRPC
5. **PostgreSQL** (5433) → Stockage
6. **Backend** → Retourne réponse gRPC
7. **Envoy** → Convertit gRPC → HTTP
8. **Frontend** → Reçoit JSON

### Ports

| Service | Port | Protocol | Usage |
|---------|------|----------|-------|
| Frontend | 5173 | HTTP | Dev server |
| Envoy | 8080 | HTTP/gRPC-Web | Proxy |
| Envoy Admin | 9901 | HTTP | Monitoring |
| Backend | 50051 | gRPC | API |
| PostgreSQL | 5433 | PostgreSQL | Database |

---

## ✅ CHECKLIST DE DÉMARRAGE

- [ ] PostgreSQL démarré (port 5433)
- [ ] Migrations exécutées
- [ ] Backend gRPC démarré (port 50051)
- [ ] Envoy démarré (port 8080)
- [ ] Dépendances frontend installées
- [ ] Frontend démarré (port 5173)
- [ ] Test de création de workflow réussi

---

## 🎉 RÉSULTAT FINAL

Une fois tout configuré, tu auras :

✅ **Frontend complètement connecté au backend**
✅ **Communication gRPC-Web via Envoy**
✅ **CRUD workflows fonctionnel**
✅ **Sauvegarde en base de données**
✅ **Architecture production-ready**
✅ **Support CORS complet**
✅ **Monitoring via Envoy admin**

**L'application sera 100% fonctionnelle avec une architecture professionnelle ! 🚀**
