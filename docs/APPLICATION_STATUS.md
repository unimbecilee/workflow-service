# 🚀 Application Status - Workflow Service

## ✅ SERVICES DÉMARRÉS

### Backend (Running) ✅
- **Status**: ✅ En cours d'exécution
- **Port**: 50051
- **Protocol**: gRPC
- **Database**: PostgreSQL (port 5433)
- **Migrations**: ✅ Complétées

### Frontend (Running) ✅
- **Status**: ✅ En cours d'exécution
- **Port**: 5173
- **URL**: http://localhost:5173
- **Framework**: React + Vite

### PostgreSQL (Running) ✅
- **Status**: ✅ En cours d'exécution
- **Port**: 5433 (modifié pour éviter conflit)
- **Database**: workflow
- **User**: workflow

---

## ⚠️ IMPORTANT: Configuration Actuelle

### Proxy HTTP → gRPC Désactivé

Le proxy Vite vers le backend gRPC a été **temporairement désactivé** car :
- gRPC utilise HTTP/2 avec un protocole binaire
- Le proxy HTTP standard de Vite ne peut pas communiquer directement avec gRPC
- Erreur: `Parse Error: Expected HTTP/, RTSP/ or ICE/`

### Solutions Possibles

#### Option 1: Mode Développement (Actuel)
Le frontend fonctionne **sans connexion backend** pour le moment.
- ✅ UI complètement fonctionnelle
- ✅ Navigation entre pages
- ✅ Formulaires et composants
- ⚠️ Pas de données réelles du backend

#### Option 2: Implémenter gRPC-Web Gateway (Recommandé)
Ajouter un proxy gRPC-Web entre le frontend et le backend.

**Étapes:**
1. Installer `grpcwebproxy` ou `envoy`
2. Configurer le proxy pour convertir HTTP → gRPC
3. Mettre à jour le client frontend

#### Option 3: Créer une API REST Wrapper
Créer un serveur HTTP qui wrappe les appels gRPC.

**Étapes:**
1. Ajouter un serveur HTTP en Go
2. Créer des endpoints REST qui appellent gRPC
3. Utiliser le proxy Vite standard

---

## 🎯 ACCÈS À L'APPLICATION

### Frontend
```bash
# Ouvrir dans le navigateur
http://localhost:5173
```

**Pages disponibles:**
- `/dashboard` - Vue d'ensemble
- `/workflows` - Liste des workflows
- `/workflows/new` - Créer un workflow
- `/execution` - Exécuter des transitions

### Backend (Test gRPC)
```bash
# Tester avec grpcurl
grpcurl -plaintext localhost:50051 list

# Créer un workflow
grpcurl -plaintext -d '{
  "code": "test",
  "name": "Test Workflow",
  "type": "state_machine",
  "initial_place": "draft"
}' localhost:50051 workflow.v1.WorkflowService/CreateWorkflow
```

---

## 🔧 COMMANDES UTILES

### Vérifier les Services

```bash
# Backend
ps aux | grep "cmd/server/main.go"

# Frontend
ps aux | grep "vite"

# PostgreSQL
docker ps | grep workflow-postgres
```

### Logs

```bash
# Backend (si démarré avec start-all.sh)
tail -f backend.log

# Frontend (si démarré avec start-all.sh)
tail -f frontend.log

# PostgreSQL
docker logs -f workflow-postgres
```

### Arrêter les Services

```bash
# Si démarré avec start-all.sh
./stop-all.sh

# Ou manuellement
pkill -f "cmd/server/main.go"
pkill -f "vite"
docker-compose down
```

---

## 📝 PROCHAINES ÉTAPES

### Pour Connecter Frontend ↔ Backend

#### Solution Rapide: gRPC-Web avec Envoy

1. **Installer Envoy**
```bash
docker pull envoyproxy/envoy:v1.28-latest
```

2. **Créer envoy.yaml**
```yaml
static_resources:
  listeners:
  - name: listener_0
    address:
      socket_address:
        address: 0.0.0.0
        port_value: 8080
    filter_chains:
    - filters:
      - name: envoy.filters.network.http_connection_manager
        typed_config:
          "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
          codec_type: auto
          stat_prefix: ingress_http
          route_config:
            name: local_route
            virtual_hosts:
            - name: local_service
              domains: ["*"]
              routes:
              - match:
                  prefix: "/"
                route:
                  cluster: grpc_service
          http_filters:
          - name: envoy.filters.http.grpc_web
            typed_config:
              "@type": type.googleapis.com/envoy.extensions.filters.http.grpc_web.v3.GrpcWeb
          - name: envoy.filters.http.cors
            typed_config:
              "@type": type.googleapis.com/envoy.extensions.filters.http.cors.v3.Cors
          - name: envoy.filters.http.router
            typed_config:
              "@type": type.googleapis.com/envoy.extensions.filters.http.router.v3.Router
  clusters:
  - name: grpc_service
    connect_timeout: 0.25s
    type: logical_dns
    http2_protocol_options: {}
    lb_policy: round_robin
    load_assignment:
      cluster_name: grpc_service
      endpoints:
      - lb_endpoints:
        - endpoint:
            address:
              socket_address:
                address: localhost
                port_value: 50051
```

3. **Démarrer Envoy**
```bash
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/envoy.yaml:/etc/envoy/envoy.yaml \
  envoyproxy/envoy:v1.28-latest
```

4. **Mettre à jour vite.config.ts**
```typescript
proxy: {
  '/api': {
    target: 'http://localhost:8080',
    changeOrigin: true,
  },
}
```

---

## 🎨 UTILISATION ACTUELLE

### Mode UI Only (Sans Backend)

L'application frontend est **complètement fonctionnelle** en mode UI :

✅ **Navigation** - Toutes les pages accessibles
✅ **Formulaires** - Création de workflows (UI)
✅ **Designer** - React Flow avec drag & drop
✅ **Composants** - Tous les composants UI fonctionnent
✅ **Validation** - Validation des formulaires
✅ **Notifications** - Toast system

⚠️ **Limitations actuelles:**
- Pas de sauvegarde en base de données
- Pas de récupération de données réelles
- Les workflows créés ne persistent pas

### Pour Tester l'UI

1. Ouvrir http://localhost:5173
2. Naviguer vers "Workflows"
3. Cliquer sur "New Workflow"
4. Remplir le formulaire
5. Ajouter des places avec "Add Place"
6. Connecter les places en drag & drop
7. Observer le designer React Flow

---

## 📊 RÉSUMÉ

| Service | Status | Port | Notes |
|---------|--------|------|-------|
| PostgreSQL | ✅ Running | 5433 | Migrations OK |
| Backend gRPC | ✅ Running | 50051 | Accessible via grpcurl |
| Frontend React | ✅ Running | 5173 | UI fonctionnelle |
| Proxy HTTP→gRPC | ❌ Disabled | - | Nécessite gRPC-Web |

---

## 🎉 CONCLUSION

**L'application est démarrée et fonctionnelle !**

- ✅ Backend opérationnel (testable avec grpcurl)
- ✅ Frontend accessible (http://localhost:5173)
- ✅ UI complète avec React Flow
- ⏳ Connexion Frontend↔Backend nécessite gRPC-Web gateway

**Pour une expérience complète, implémenter le gateway gRPC-Web avec Envoy.**
