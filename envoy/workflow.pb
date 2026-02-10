
‚G
$pkg/proto/workflow/v1/workflow.protoworkflow.v1"¥
CreateWorkflowRequest
code (	Rcode
name (	Rname 
description (	Rdescription
type (	Rtype#
initial_place (	RinitialPlaceL
metadata (20.workflow.v1.CreateWorkflowRequest.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"S
CreateWorkflowResponse
workflow_id (	R
workflowId
version (	Rversion"S
GetWorkflowRequest#
workflow_code (	RworkflowCode
version (	Rversion"à
GetWorkflowResponse
workflow_id (	R
workflowId
code (	Rcode
name (	Rname 
description (	Rdescription
type (	Rtype
version (	Rversion#
initial_place (	RinitialPlace*
places (2.workflow.v1.PlaceRplaces9
transitions	 (2.workflow.v1.TransitionRtransitionsJ
metadata
 (2..workflow.v1.GetWorkflowResponse.MetadataEntryRmetadata
	is_active (RisActive;
MetadataEntry
key (	Rkey
value (	Rvalue:8"h
ListWorkflowsRequest
page (Rpage
	page_size (RpageSize
active_only (R
activeOnly"t
ListWorkflowsResponse:
	workflows (2.workflow.v1.WorkflowSummaryR	workflows
total_count (R
totalCount"Ä
WorkflowSummary
workflow_id (	R
workflowId
code (	Rcode
name (	Rname
type (	Rtype
version (	Rversion
	is_active (RisActive

created_at (	R	createdAt"ý
UpdateWorkflowRequest#
workflow_code (	RworkflowCode
name (	Rname 
description (	RdescriptionL
metadata (20.workflow.v1.UpdateWorkflowRequest.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"2
UpdateWorkflowResponse
success (Rsuccess"V
DeleteWorkflowRequest#
workflow_code (	RworkflowCode
version (	Rversion"2
DeleteWorkflowResponse
success (Rsuccess"™
AddPlaceRequest#
workflow_code (	RworkflowCode
code (	Rcode
name (	Rname 
description (	Rdescription
type (	RtypeF
metadata (2*.workflow.v1.AddPlaceRequest.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"-
AddPlaceResponse
place_id (	RplaceId"–
UpdatePlaceRequest#
workflow_code (	RworkflowCode

place_code (	R	placeCode
name (	Rname 
description (	RdescriptionI
metadata (2-.workflow.v1.UpdatePlaceRequest.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"/
UpdatePlaceResponse
success (Rsuccess"X
DeletePlaceRequest#
workflow_code (	RworkflowCode

place_code (	R	placeCode"/
DeletePlaceResponse
success (Rsuccess"à
Place
code (	Rcode
name (	Rname 
description (	Rdescription
type (	Rtype<
metadata (2 .workflow.v1.Place.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"ç
AddTransitionRequest#
workflow_code (	RworkflowCode
code (	Rcode
name (	Rname 
description (	Rdescription
from_places (	R
fromPlaces
to_place (	RtoPlace
priority (RpriorityK
metadata (2/.workflow.v1.AddTransitionRequest.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"<
AddTransitionResponse#
transition_id (	RtransitionId"¡
UpdateTransitionRequest#
workflow_code (	RworkflowCode'
transition_code (	RtransitionCode
name (	Rname 
description (	Rdescription
from_places (	R
fromPlaces
to_place (	RtoPlace
priority (Rpriority

is_enabled (R	isEnabledN
metadata	 (22.workflow.v1.UpdateTransitionRequest.MetadataEntryRmetadata;
MetadataEntry
key (	Rkey
value (	Rvalue:8"4
UpdateTransitionResponse
success (Rsuccess"g
DeleteTransitionRequest#
workflow_code (	RworkflowCode'
transition_code (	RtransitionCode"4
DeleteTransitionResponse
success (Rsuccess"ù

Transition
code (	Rcode
name (	Rname 
description (	Rdescription
from_places (	R
fromPlaces
to_place (	RtoPlace*
guards (2.workflow.v1.GuardRguards
priority (Rpriority

is_enabled (R	isEnabled"è
AddGuardRequest#
workflow_code (	RworkflowCode'
transition_code (	RtransitionCode
name (	Rname
type (	Rtype

expression (	R
expression#
error_message (	RerrorMessage
priority (Rpriority"-
AddGuardResponse
guard_id (	RguardId"Ã
UpdateGuardRequest
guard_id (	RguardId
name (	Rname

expression (	R
expression#
error_message (	RerrorMessage
priority (Rpriority

is_enabled (R	isEnabled"/
UpdateGuardResponse
success (Rsuccess"/
DeleteGuardRequest
guard_id (	RguardId"/
DeleteGuardResponse
success (Rsuccess"Ê
Guard
guard_id (	RguardId
name (	Rname
type (	Rtype

expression (	R
expression#
error_message (	RerrorMessage
priority (Rpriority

is_enabled (R	isEnabled"ê
ApplyTransitionRequest#
workflow_code (	RworkflowCode!
subject_type (	RsubjectType

subject_id (	R	subjectId'
transition_code (	RtransitionCodeJ
context (20.workflow.v1.ApplyTransitionRequest.ContextEntryRcontext
executed_by (	R
executedByW
user_context (24.workflow.v1.ApplyTransitionRequest.UserContextEntryRuserContext:
ContextEntry
key (	Rkey
value (	Rvalue:8>
UserContextEntry
key (	Rkey
value (	Rvalue:8"š
ApplyTransitionResponse
success (Rsuccess

new_places (	R	newPlaces#
error_message (	RerrorMessage!
execution_id (	RexecutionId"Ã
CanTransitionRequest#
workflow_code (	RworkflowCode!
subject_type (	RsubjectType

subject_id (	R	subjectId'
transition_code (	RtransitionCodeH
context (2..workflow.v1.CanTransitionRequest.ContextEntryRcontextU
user_context (22.workflow.v1.CanTransitionRequest.UserContextEntryRuserContext:
ContextEntry
key (	Rkey
value (	Rvalue:8>
UserContextEntry
key (	Rkey
value (	Rvalue:8"€
CanTransitionResponse
can (Rcan
reason (	Rreason=
guard_results (2.workflow.v1.GuardResultRguardResults"^
GuardResult

guard_name (	R	guardName
passed (Rpassed
message (	Rmessage"z
GetMarkingRequest#
workflow_code (	RworkflowCode!
subject_type (	RsubjectType

subject_id (	R	subjectId"ý
GetMarkingResponse%
current_places (	RcurrentPlacesF
context (2,.workflow.v1.GetMarkingResponse.ContextEntryRcontext

created_at (	R	createdAt

updated_at (	R	updatedAt:
ContextEntry
key (	Rkey
value (	Rvalue:8"²
GetEnabledTransitionsRequest#
workflow_code (	RworkflowCode!
subject_type (	RsubjectType

subject_id (	R	subjectIdP
context (26.workflow.v1.GetEnabledTransitionsRequest.ContextEntryRcontext]
user_context (2:.workflow.v1.GetEnabledTransitionsRequest.UserContextEntryRuserContext:
ContextEntry
key (	Rkey
value (	Rvalue:8>
UserContextEntry
key (	Rkey
value (	Rvalue:8"a
GetEnabledTransitionsResponse@
transitions (2.workflow.v1.EnabledTransitionRtransitions"”
EnabledTransition
code (	Rcode
name (	Rname 
description (	Rdescription
to_place (	RtoPlace
warnings (	Rwarnings2µ
WorkflowServiceY
CreateWorkflow".workflow.v1.CreateWorkflowRequest#.workflow.v1.CreateWorkflowResponseP
GetWorkflow.workflow.v1.GetWorkflowRequest .workflow.v1.GetWorkflowResponseV
ListWorkflows!.workflow.v1.ListWorkflowsRequest".workflow.v1.ListWorkflowsResponseY
UpdateWorkflow".workflow.v1.UpdateWorkflowRequest#.workflow.v1.UpdateWorkflowResponseY
DeleteWorkflow".workflow.v1.DeleteWorkflowRequest#.workflow.v1.DeleteWorkflowResponseG
AddPlace.workflow.v1.AddPlaceRequest.workflow.v1.AddPlaceResponseP
UpdatePlace.workflow.v1.UpdatePlaceRequest .workflow.v1.UpdatePlaceResponseP
DeletePlace.workflow.v1.DeletePlaceRequest .workflow.v1.DeletePlaceResponseV
AddTransition!.workflow.v1.AddTransitionRequest".workflow.v1.AddTransitionResponse_
UpdateTransition$.workflow.v1.UpdateTransitionRequest%.workflow.v1.UpdateTransitionResponse_
DeleteTransition$.workflow.v1.DeleteTransitionRequest%.workflow.v1.DeleteTransitionResponseG
AddGuard.workflow.v1.AddGuardRequest.workflow.v1.AddGuardResponseP
UpdateGuard.workflow.v1.UpdateGuardRequest .workflow.v1.UpdateGuardResponseP
DeleteGuard.workflow.v1.DeleteGuardRequest .workflow.v1.DeleteGuardResponse\
ApplyTransition#.workflow.v1.ApplyTransitionRequest$.workflow.v1.ApplyTransitionResponseV
CanTransition!.workflow.v1.CanTransitionRequest".workflow.v1.CanTransitionResponseM

GetMarking.workflow.v1.GetMarkingRequest.workflow.v1.GetMarkingResponsen
GetEnabledTransitions).workflow.v1.GetEnabledTransitionsRequest*.workflow.v1.GetEnabledTransitionsResponseB3Z1github.com/workflow-service/pkg/proto/workflow/v1bproto3