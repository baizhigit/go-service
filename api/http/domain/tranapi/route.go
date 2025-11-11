package tranapi

import (
	"net/http"

	"github.com/baizhigit/go-service/api/http/api/mid"
	"github.com/baizhigit/go-service/app/api/authclient"
	"github.com/baizhigit/go-service/app/domain/tranapp"
	"github.com/baizhigit/go-service/business/api/sqldb"
	"github.com/baizhigit/go-service/business/domain/productbus"
	"github.com/baizhigit/go-service/business/domain/userbus"
	"github.com/baizhigit/go-service/foundation/logger"
	"github.com/baizhigit/go-service/foundation/web"
	"github.com/jmoiron/sqlx"
)

// Config contains all the mandatory systems required by handlers.
type Config struct {
	Log        *logger.Logger
	DB         *sqlx.DB
	UserBus    *userbus.Business
	ProductBus *productbus.Business
	AuthClient *authclient.Client
}

// Routes adds specific routes for this group.
func Routes(app *web.App, cfg Config) {
	const version = "v1"

	authen := mid.Authenticate(cfg.Log, cfg.AuthClient)
	transaction := mid.BeginCommitRollback(cfg.Log, sqldb.NewBeginner(cfg.DB))

	api := newAPI(tranapp.NewApp(cfg.UserBus, cfg.ProductBus))
	app.Handle(http.MethodPost, version, "/tranexample", api.create, authen, transaction)
}
