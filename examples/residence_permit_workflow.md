# 📋 Exemple : Workflow de Gestion de Permis de Résidence

## 🎯 Cas d'Usage : Document de Permis de Résidence

Ce workflow gère le cycle de vie d'une demande de permis de résidence, de la soumission initiale jusqu'à l'approbation finale.

---

## 🔄 Workflow : `residence_permit_application`

### Places (États)

1. **draft** (initial) - Brouillon de la demande
2. **submitted** - Demande soumise
3. **under_review** - En cours d'examen
4. **documents_requested** - Documents supplémentaires demandés
5. **approved** - Approuvé
6. **rejected** - Rejeté

### Transitions

1. **submit** : draft → submitted
2. **start_review** : submitted → under_review
3. **request_documents** : under_review → documents_requested
4. **resubmit** : documents_requested → under_review
5. **approve** : under_review → approved
6. **reject** : under_review → rejected

---

## 🚀 ÉTAPE 1 : Créer le Workflow

```bash
# Créer le workflow
grpcurl -plaintext -d '{
  "code": "residence_permit_application",
  "name": "Residence Permit Application",
  "description": "Workflow for managing residence permit applications",
  "type": "state_machine",
  "initial_place": "draft",
  "metadata": {
    "department": "immigration",
    "version": "1.0"
  }
}' localhost:50051 workflow.v1.WorkflowService/CreateWorkflllow
```

---

## 📍 ÉTAPE 2 : Ajouter les Places

```bash
# Place 1: draft (initial)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "draft",
  "name": "Draft",
  "description": "Application is being prepared",
  "type": "initial",
  "metadata": {
    "color": "#gray",
    "icon": "edit"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddPlace

# Place 2: submitted
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "submitted",
  "name": "Submitted",
  "description": "Application has been submitted",
  "type": "intermediate",
  "metadata": {
    "color": "#blue",
    "icon": "send"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddPlace

# Place 3: under_review
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "under_review",
  "name": "Under Review",
  "description": "Application is being reviewed by an officer",
  "type": "intermediate",
  "metadata": {
    "color": "#yellow",
    "icon": "eye"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddPlace

# Place 4: documents_requested
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "documents_requested",
  "name": "Documents Requested",
  "description": "Additional documents are required",
  "type": "intermediate",
  "metadata": {
    "color": "#orange",
    "icon": "file-text"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddPlace

# Place 5: approved
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "approved",
  "name": "Approved",
  "description": "Application has been approved",
  "type": "final",
  "metadata": {
    "color": "#green",
    "icon": "check-circle"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddPlace

# Place 6: rejected
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "rejected",
  "name": "Rejected",
  "description": "Application has been rejected",
  "type": "final",
  "metadata": {
    "color": "#red",
    "icon": "x-circle"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddPlace
```

---

## ➡️ ÉTAPE 3 : Ajouter les Transitions

```bash
# Transition 1: submit (draft → submitted)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "submit",
  "name": "Submit Application",
  "description": "Submit the application for processing",
  "from_places": ["draft"],
  "to_place": "submitted",
  "priority": 1,
  "metadata": {
    "requires_confirmation": true,
    "notification": "email"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddTransition

# Transition 2: start_review (submitted → under_review)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "start_review",
  "name": "Start Review",
  "description": "Begin reviewing the application",
  "from_places": ["submitted"],
  "to_place": "under_review",
  "priority": 1,
  "metadata": {
    "requires_role": "immigration_officer"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddTransition

# Transition 3: request_documents (under_review → documents_requested)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "request_documents",
  "name": "Request Additional Documents",
  "description": "Request additional documents from applicant",
  "from_places": ["under_review"],
  "to_place": "documents_requested",
  "priority": 1,
  "metadata": {
    "notification": "email_and_sms"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddTransition

# Transition 4: resubmit (documents_requested → under_review)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "resubmit",
  "name": "Resubmit with Documents",
  "description": "Resubmit application with additional documents",
  "from_places": ["documents_requested"],
  "to_place": "under_review",
  "priority": 1,
  "metadata": {
    "requires_documents": true
  }
}' localhost:50051 workflow.v1.WorkflowService/AddTransition

# Transition 5: approve (under_review → approved)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "approve",
  "name": "Approve Application",
  "description": "Approve the residence permit application",
  "from_places": ["under_review"],
  "to_place": "approved",
  "priority": 2,
  "metadata": {
    "requires_role": "senior_officer",
    "generates_permit": true
  }
}' localhost:50051 workflow.v1.WorkflowService/AddTransition

# Transition 6: reject (under_review → rejected)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "code": "reject",
  "name": "Reject Application",
  "description": "Reject the residence permit application",
  "from_places": ["under_review"],
  "to_place": "rejected",
  "priority": 2,
  "metadata": {
    "requires_reason": true,
    "notification": "email_with_reason"
  }
}' localhost:50051 workflow.v1.WorkflowService/AddTransition
```

---

## 🛡️ ÉTAPE 4 : Ajouter des Guards (Optionnel)

```bash
# Guard 1: Vérifier que l'application est complète avant soumission
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "transition_code": "submit",
  "name": "Check Application Complete",
  "type": "expression",
  "expression": "application.documents_count >= 3 && application.passport_valid == true",
  "error_message": "Application must have at least 3 documents and a valid passport",
  "priority": 1
}' localhost:50051 workflow.v1.WorkflowService/AddGuard

# Guard 2: Vérifier le rôle pour approuver
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "transition_code": "approve",
  "name": "Check Senior Officer Role",
  "type": "role",
  "expression": "senior_officer",
  "error_message": "Only senior officers can approve applications",
  "priority": 1
}' localhost:50051 workflow.v1.WorkflowService/AddGuard

# Guard 3: Vérifier le délai de traitement
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "transition_code": "approve",
  "name": "Check Processing Time",
  "type": "expression",
  "expression": "days_since_submission >= 7",
  "error_message": "Application must be reviewed for at least 7 days",
  "priority": 2
}' localhost:50051 workflow.v1.WorkflowService/AddGuard
```

---

## 🎬 ÉTAPE 5 : Tester le Workflow

### Scénario 1 : Application Approuvée

```bash
# 1. Créer une nouvelle demande (ID: APP-001)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-001",l
  "transition_code": "submit",
  "executed_by": "applicant@example.com",
  "context": {
    "application": {
      "documents_count": 5,
      "passport_valid": true
    }
  },
  "user_context": {
    "user_id": "user_123",
    "email": "applicant@example.com"
  }
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition

# 2. Démarrer la révision
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-001",
  "transition_code": "start_review",
  "executed_by": "officer@immigration.gov",
  "user_context": {
    "user_id": "officer_456",
    "role": "immigration_officer"
  }
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition

# 3. Approuver l'application
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-001",
  "transition_code": "approve",
  "executed_by": "senior@immigration.gov",
  "context": {
    "days_since_submission": 10,
    "review_notes": "All documents verified and valid"
  },l
  "user_context": {
    "user_id": "senior_789",
    "role": "senior_officer"
  }
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition
```

### Scénario 2 : Documents Supplémentaires Requis

```bash
# 1. Soumettre une nouvelle demande (ID: APP-002)
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-002",
  "transition_code": "submit",
  "executed_by": "applicant2@example.com",
  "context": {
    "application": {
      "documents_count": 4,
      "passport_valid": true
    }
  }
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition

# 2. Démarrer la révision
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-002",
  "transition_code": "start_review",
  "executed_by": "officer@immigration.gov"
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition

# 3. Demander des documents supplémentaires
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-002",
  "transition_code": "request_documents",
  "executed_by": "officer@immigration.gov",
  "context": {
    "requested_documents": ["proof_of_address", "employment_letter"]
  }
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition

# 4. Resoumettre avec les documents
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-002",
  "transition_code": "resubmit",
  "executed_by": "applicant2@example.com",
  "context": {
    "new_documents": ["proof_of_address.pdf", "employment_letter.pdf"]
  }
}' localhost:50051 workflow.v1.WorkflowService/ApplyTransition
```

---

## 📊 ÉTAPE 6 : Consulter l'État et l'Historique

```bash
# Obtenir l'état actuel d'une demande
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-001"
}' localhost:50051 workflow.v1.WorkflowService/GetMarking

# Obtenir les transitions disponibles
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-002",
  "user_context": {
    "role": "immigration_officer"
  }
}' localhost:50051 workflow.v1.WorkflowService/GetEnabledTransitions

# Vérifier si une transition est possible
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "subject_type": "residence_permit_application",
  "subject_id": "APP-002",
  "transition_code": "approve",
  "user_context": {
    "role": "senior_officer"
  }
}' localhost:50051 workflow.v1.WorkflowService/CanTransition
```

---

## 🔗 ÉTAPE 7 : Intégration avec ton Module doc_resi_permit

### Dans ton code Go (doc_resi_permit)

```go
package main

import (
    "context"
    "log"
    
    pb "path/to/workflow/v1"
    "google.golang.org/grpc"
)

func main() {
    // Connexion au service workflow
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()
    
    client := pb.NewWorkflowServiceClient(conn)
    
    // Exemple: Soumettre une demande
    applicationID := "APP-12345"
    
    _, err = client.ApplyTransition(context.Background(), &pb.ApplyTransitionRequest{
        WorkflowCode: "residence_permit_application",
        SubjectType:  "residence_permit_application",
        SubjectId:    applicationID,
        TransitionCode: "submit",
        ExecutedBy:   "user@example.com",
        Context: map[string]interface{}{
            "application": map[string]interface{}{
                "documents_count": 5,
                "passport_valid":  true,
            },
        },
    })
    
    if err != nil {
        log.Printf("Failed to submit: %v", err)
        return
    }
    
    log.Printf("Application %s submitted successfully", applicationID)
}
```

---

## 📈 ÉTAPE 8 : Visualiser dans l'UI

1. Ouvre http://localhost:5173
2. Va sur "Workflows"
3. Clique sur "residence_permit_application"
4. Tu verras le diagramme visuel avec React Flow
5. Va sur "Execution" pour tester les transitions

---

## 🎯 Cas d'Usage Avancés

### Webhook Guard (Vérification externe)

```bash
# Guard avec webhook pour vérifier le casier judiciaire
grpcurl -plaintext -d '{
  "workflow_code": "residence_permit_application",
  "transition_code": "approve",
  "name": "Check Criminal Record",
  "type": "webhook",
  "expression": "https://api.justice.gov/check-record",
  "error_message": "Criminal record check failed",
  "priority": 1
}' localhost:50051 workflow.v1.WorkflowService/AddGuard
```

### Metadata pour Tracking

```json
{
  "application_id": "APP-001",
  "applicant_name": "John Doe",
  "nationality": "USA",
  "application_date": "2026-01-22",
  "documents": [
    "passport.pdf",
    "photo.jpg",
    "proof_of_address.pdf"
  ]
}
```

---

## ✅ Résumé

Tu as maintenant un workflow complet pour gérer les demandes de permis de résidence avec :

- ✅ 6 états (places)
- ✅ 6 transitions
- ✅ Guards pour validation
- ✅ Historique complet
- ✅ Intégration avec ton module

**Teste-le maintenant avec les commandes ci-dessus ! 🚀**
