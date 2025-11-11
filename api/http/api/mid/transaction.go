package mid

import (
	"context"
	"fmt"
	"net/http"

	"github.com/baizhigit/go-service/app/api/mid"
	"github.com/baizhigit/go-service/business/api/transaction"
	"github.com/baizhigit/go-service/foundation/logger"
	"github.com/baizhigit/go-service/foundation/web"
)

// BeginCommitRollback executes the transaction middleware functionality.
func BeginCommitRollback(log *logger.Logger, bgn transaction.Beginner) web.MidHandler {
	m := func(handler web.Handler) web.Handler {
		h := func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
			hdl := func(ctx context.Context) error {
				if err := handler(ctx, w, r); err != nil {
					return fmt.Errorf("EXECUTE TRANSACTION: %w", err)
				}
				return nil
			}

			return mid.BeginCommitRollback(ctx, log, bgn, hdl)
		}

		return h
	}

	return m
}
