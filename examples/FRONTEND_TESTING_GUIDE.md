# 🎨 Guide de Test Frontend - Workflow de Permis de Résidence

## 🚀 Tester le Workflow dans l'Interface React

Ce guide te montre comment créer et tester un workflow de permis de résidence directement dans l'interface utilisateur.

---

## 📋 ÉTAPE 1 : Accéder à l'Application

1. Ouvre ton navigateur
2. Va sur **http://localhost:5173**
3. Tu devrais voir le Dashboard

---

## ➕ ÉTAPE 2 : Créer un Nouveau Workflow

### Dans l'Interface :

1. **Clique sur "Workflows"** dans la sidebar (à gauche)
2. **Clique sur le bouton "New Workflow"** (en haut à droite)
3. Tu arrives sur le **Designer**

### Remplir le Formulaire :

Dans le panneau de gauche "Workflow Properties" :

```
Code: residence_permit_application
Name: Residence Permit Application
Type: State Machine
Initial Place: draft
Description: Workflow for managing residence permit applications
```

**Ne clique pas encore sur Save !** On va d'abord créer le diagramme visuel.

---

## 🎨 ÉTAPE 3 : Créer le Diagramme Visuel

### Ajouter les Places (États)

Clique sur le bouton **"Add Place"** 6 fois pour créer :

1. **draft** (initial - vert)
   - Double-clique sur le nœud pour éditer
   - Label: "Draft"
   - Type: initial

2. **submitted** (bleu)
   - Label: "Submitted"
   - Type: intermediate

3. **under_review** (jaune)
   - Label: "Under Review"
   - Type: intermediate

4. **documents_requested** (orange)
   - Label: "Documents Requested"
   - Type: intermediate

5. **approved** (vert)
   - Label: "Approved"
   - Type: final

6. **rejected** (rouge)
   - Label: "Rejected"
   - Type: final

### Connecter les Places (Drag & Drop)

**Utilise React Flow pour connecter les places :**

1. **Clique sur le point en bas** d'une place (source)
2. **Tire jusqu'au point en haut** d'une autre place (destination)
3. Une flèche se crée automatiquement

**Crée ces connexions :**

```
draft → submitted (submit)
submitted → under_review (start_review)
under_review → documents_requested (request_documents)
documents_requested → under_review (resubmit)
under_review → approved (approve)
under_review → rejected (reject)
```

### Organiser le Diagramme

**Dispose les places comme ceci :**

```
                    [draft]
                       ↓
                  [submitted]
                       ↓
                [under_review] ----→ [approved]
                   ↓      ↑              
    [documents_requested] |
                          |
                    [rejected]
```

**Astuce :** Drag & drop les places pour les positionner !

---

## 💾 ÉTAPE 4 : Sauvegarder le Workflow

1. **Vérifie les statistiques** dans le panneau de gauche :
   - Places: 6
   - Transitions: 6

2. **Clique sur "Save"** (en haut à droite)

3. Tu devrais voir une **notification de succès** (toast vert)

4. Tu es redirigé vers la **liste des workflows**

---

## 🔍 ÉTAPE 5 : Vérifier le Workflow Créé

### Dans la Liste des Workflows :

Tu devrais voir ta carte :

```
┌─────────────────────────────────────┐
│ Residence Permit Application   [Active] │
│ residence_permit_application           │
│                                        │
│ Workflow for managing residence...    │
│                                        │
│ state_machine  v1.0                   │
│ 6 places • 6 transitions              │
│                                        │
│ Updated just now                       │
│                                        │
│ [Edit]  [Execute]                     │
└─────────────────────────────────────┘
```

---

## ▶️ ÉTAPE 6 : Tester l'Exécution du Workflow

### Scénario de Test : Demande Approuvée

1. **Clique sur "Execute"** sur la carte du workflow
   - OU clique sur "Execution" dans la sidebar

2. **Remplis le formulaire d'exécution :**

#### Test 1 : Soumettre une Demande

```
Workflow: residence_permit_application
Subject Type: residence_permit_application
Subject ID: APP-001
Transition: submit
```

**Clique sur "Execute Transition"**

✅ Tu devrais voir :
- Notification de succès
- État actuel : "submitted"

#### Test 2 : Démarrer la Révision

```
Subject ID: APP-001
Transition: start_review
```

**Execute**

✅ État actuel : "under_review"

#### Test 3 : Approuver

```
Subject ID: APP-001
Transition: approve
```

**Execute**

✅ État actuel : "approved" (état final vert)

---

## 🔄 ÉTAPE 7 : Tester un Autre Scénario

### Scénario : Documents Supplémentaires

1. **Nouvelle demande :**
   ```
   Subject ID: APP-002
   Transition: submit
   ```

2. **Démarrer révision :**
   ```
   Subject ID: APP-002
   Transition: start_review
   ```

3. **Demander documents :**
   ```
   Subject ID: APP-002
   Transition: request_documents
   ```
   ✅ État : "documents_requested"

4. **Resoumettre :**
   ```
   Subject ID: APP-002
   Transition: resubmit
   ```
   ✅ État : "under_review"

5. **Approuver :**
   ```
   Subject ID: APP-002
   Transition: approve
   ```
   ✅ État : "approved"

---

## 📊 ÉTAPE 8 : Visualiser l'Historique

### Dans la Page Execution :

Tu devrais voir la section **"Transition History"** qui affiche :

```
┌─────────────────────────────────────────┐
│ Transition History                      │
├─────────────────────────────────────────┤
│ APP-001                                 │
│ ✓ submit      draft → submitted         │
│ ✓ start_review submitted → under_review │
│ ✓ approve     under_review → approved   │
│                                         │
│ APP-002                                 │
│ ✓ submit           draft → submitted    │
│ ✓ start_review     submitted → under... │
│ ✓ request_documents under_review → ... │
│ ✓ resubmit         documents... → ...   │
│ ✓ approve          under_review → ...   │
└─────────────────────────────────────────┘
```

---

## 🎯 ÉTAPE 9 : Voir les Statistiques

### Retour au Dashboard

1. **Clique sur "Dashboard"** dans la sidebar

2. Tu devrais voir les statistiques mises à jour :

```
┌──────────────────┐  ┌──────────────────┐
│ Total Workflows  │  │ Total Places     │
│       1          │  │       6          │
│ 1 active         │  │ Across all...    │
└──────────────────┘  └──────────────────┘

┌──────────────────┐  ┌──────────────────┐
│ Total Transitions│  │ Success Rate     │
│       6          │  │     98.5%        │
│ Available...     │  │ Last 30 days     │
└──────────────────┘  └──────────────────┘
```

### Recent Workflows

Tu verras ton workflow dans la liste :

```
Residence Permit Application
residence_permit_application
[Active] state_machine
```

---

## 🔧 ÉTAPE 10 : Modifier le Workflow

1. **Va sur "Workflows"**
2. **Clique sur "Edit"** sur ta carte
3. Tu retournes dans le **Designer**
4. Tu peux :
   - Ajouter de nouvelles places
   - Créer de nouvelles connexions
   - Modifier les propriétés
   - Réorganiser le diagramme

---

## 🎨 Fonctionnalités du Designer React Flow

### Navigation

- **Zoom** : Molette de la souris
- **Pan** : Clic droit + drag
- **Sélection** : Clic sur un nœud
- **Connexion** : Drag du point source au point cible

### Contrôles (en bas à gauche)

- **+** : Zoom in
- **-** : Zoom out
- **⊡** : Fit to view
- **🔒** : Lock/unlock

### MiniMap (en bas à droite)

- Vue d'ensemble du workflow
- Navigation rapide

---

## 🎯 Cas d'Usage Réels avec doc_resi_permit

### Intégration dans ton Module

Quand un utilisateur soumet une demande dans **doc_resi_permit** :

1. **Créer un sujet** avec l'ID de la demande
   ```
   Subject ID: DOC-RES-2026-001
   ```

2. **Appliquer la transition "submit"**
   - Via l'UI : Page Execution
   - Via API : Appel gRPC depuis ton backend

3. **Suivre l'état** en temps réel
   - Dashboard : Voir toutes les demandes
   - Execution : Voir l'état actuel

4. **Historique complet**
   - Qui a fait quoi et quand
   - Audit trail automatique

---

## 🐛 Troubleshooting

### Le workflow ne se sauvegarde pas

**Problème** : Erreur lors du save

**Solution** :
- Vérifie que tous les champs requis sont remplis
- Vérifie que le code est unique
- Regarde la console du navigateur (F12)

### Les transitions ne s'exécutent pas

**Problème** : Erreur "transition not allowed"

**Solution** :
- Vérifie que tu es dans le bon état
- Vérifie que la transition existe
- Vérifie les guards (si configurés)

### Le diagramme ne s'affiche pas

**Problème** : Canvas vide

**Solution** :
- Rafraîchis la page (F5)
- Vérifie que React Flow est chargé
- Regarde les erreurs dans la console

---

## ✅ Checklist de Test

- [ ] Dashboard s'affiche correctement
- [ ] Peut créer un nouveau workflow
- [ ] Peut ajouter des places avec "Add Place"
- [ ] Peut connecter les places en drag & drop
- [ ] Peut sauvegarder le workflow
- [ ] Workflow apparaît dans la liste
- [ ] Peut exécuter des transitions
- [ ] Peut voir l'état actuel
- [ ] Peut voir l'historique
- [ ] Statistiques se mettent à jour

---

## 🎉 Résultat Final

Tu as maintenant :

✅ Un workflow visuel créé dans l'UI  
✅ 6 états connectés avec React Flow  
✅ Exécution de transitions testée  
✅ Historique des actions visible  
✅ Intégration prête pour doc_resi_permit  

**Ton workflow de permis de résidence est opérationnel ! 🚀**

---

## 📸 Captures d'Écran Attendues

### Dashboard
```
┌─────────────────────────────────────────┐
│  Workflow Manager                       │
├─────────────────────────────────────────┤
│ [Dashboard] [Workflows] [Execution]     │
├─────────────────────────────────────────┤
│                                         │
│  Dashboard                              │
│  Overview of your workflow system       │
│                                         │
│  [Stats Cards...]                       │
│                                         │
└─────────────────────────────────────────┘
```

### Designer
```
┌─────────────────────────────────────────┐
│ New Workflow            [Test] [Save]   │
├───────┬─────────────────────────────────┤
│Props  │                                 │
│       │     [draft]                     │
│Code   │        ↓                        │
│Name   │   [submitted]                   │
│Type   │        ↓                        │
│...    │  [under_review] → [approved]    │
│       │        ↓                        │
│Stats  │  [documents_requested]          │
│Places │        ↓                        │
│Trans  │   [rejected]                    │
└───────┴─────────────────────────────────┘
```

### Execution
```
┌─────────────────────────────────────────┐
│ Workflow Execution                      │
├─────────────────────────────────────────┤
│ Execute Transition                      │
│                                         │
│ Workflow: [residence_permit_app... ▼]  │
│ Subject Type: [residence_permit... ]   │
│ Subject ID: [APP-001            ]      │
│ Transition: [submit             ▼]    │
│                                         │
│ [Execute Transition]                    │
├─────────────────────────────────────────┤
│ Current State                           │
│ APP-001: submitted                      │
└─────────────────────────────────────────┘
```

**Teste maintenant dans ton navigateur ! 🎨**
