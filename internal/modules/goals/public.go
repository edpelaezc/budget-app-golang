package goals

import "context"

type ModuleAPI interface {
    GetGoalProgress(ctx context.Context, goalID string) (float64, error)
}
