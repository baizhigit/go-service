package vproductapi

import (
	"net/http"

	"github.com/baizhigit/go-service/api/http/api/mid"
	"github.com/baizhigit/go-service/app/api/auth"
	"github.com/baizhigit/go-service/app/api/authclient"
	"github.com/baizhigit/go-service/app/domain/vproductapp"
	"github.com/baizhigit/go-service/business/domain/userbus"
	"github.com/baizhigit/go-service/business/domain/vproductbus"
	"github.com/baizhigit/go-service/foundation/logger"
	"github.com/baizhigit/go-service/foundation/web"
)

// Config contains all the mandatory systems required by handlers.
type Config struct {
	Log         *logger.Logger
	UserBus     *userbus.Business
	VProductBus *vproductbus.Business
	AuthClient  *authclient.Client
}

// Routes adds specific routes for this group.
func Routes(app *web.App, cfg Config) {
	const version = "v1"

	authen := mid.Authenticate(cfg.Log, cfg.AuthClient)
	ruleAdmin := mid.Authorize(cfg.Log, cfg.AuthClient, auth.RuleAdminOnly)

	api := newAPI(vproductapp.NewApp(cfg.VProductBus))
	app.Handle(http.MethodGet, version, "/vproducts", api.query, authen, ruleAdmin)
}
