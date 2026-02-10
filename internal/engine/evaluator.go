package engine

import (
	"context"
	"fmt"

	"github.com/expr-lang/expr"
	"github.com/workflow-service/internal/domain"
)

type GuardResult struct {
	GuardName string
	Passed    bool
	Message   string
}

type Evaluator struct{}

func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

func (e *Evaluator) Evaluate(ctx context.Context, guard *domain.Guard, subjectContext, userContext map[string]string) GuardResult {
	switch guard.Type {
	case domain.GuardTypeExpression:
		return e.evaluateExpression(guard, subjectContext, userContext)
	case domain.GuardTypeRole:
		return e.evaluateRole(guard, userContext)
	default:
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   fmt.Sprintf("unknown guard type: %s", guard.Type),
		}
	}
}

func (e *Evaluator) evaluateExpression(guard *domain.Guard, subjectContext, userContext map[string]string) GuardResult {
	env := map[string]interface{}{
		"subject": subjectContext,
		"user":    userContext,
	}

	program, err := expr.Compile(guard.Expression, expr.Env(env))
	if err != nil {
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   fmt.Sprintf("expression compilation error: %v", err),
		}
	}

	output, err := expr.Run(program, env)
	if err != nil {
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   fmt.Sprintf("expression evaluation error: %v", err),
		}
	}

	result, ok := output.(bool)
	if !ok {
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   "expression did not return boolean",
		}
	}

	if !result {
		errorMsg := guard.ErrorMessage
		if errorMsg == "" {
			errorMsg = fmt.Sprintf("guard '%s' failed", guard.Name)
		}
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   errorMsg,
		}
	}

	return GuardResult{
		GuardName: guard.Name,
		Passed:    true,
		Message:   "passed",
	}
}

func (e *Evaluator) evaluateRole(guard *domain.Guard, userContext map[string]string) GuardResult {
	requiredRole := guard.Expression
	userRole, ok := userContext["role"]
	if !ok {
		errorMsg := guard.ErrorMessage
		if errorMsg == "" {
			errorMsg = "user role not provided"
		}
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   errorMsg,
		}
	}

	if userRole != requiredRole {
		errorMsg := guard.ErrorMessage
		if errorMsg == "" {
			errorMsg = fmt.Sprintf("required role: %s, user role: %s", requiredRole, userRole)
		}
		return GuardResult{
			GuardName: guard.Name,
			Passed:    false,
			Message:   errorMsg,
		}
	}

	return GuardResult{
		GuardName: guard.Name,
		Passed:    true,
		Message:   "passed",
	}
}
