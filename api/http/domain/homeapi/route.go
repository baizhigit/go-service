package homeapi

import (
	"net/http"

	"github.com/baizhigit/go-service/api/http/api/mid"
	"github.com/baizhigit/go-service/app/api/auth"
	"github.com/baizhigit/go-service/app/api/authclient"
	"github.com/baizhigit/go-service/app/domain/homeapp"
	"github.com/baizhigit/go-service/business/domain/homebus"
	"github.com/baizhigit/go-service/business/domain/userbus"
	"github.com/baizhigit/go-service/foundation/logger"
	"github.com/baizhigit/go-service/foundation/web"
)

// Config contains all the mandatory systems required by handlers.
type Config struct {
	Log        *logger.Logger
	UserBus    *userbus.Business
	HomeBus    *homebus.Business
	AuthClient *authclient.Client
}

// Routes adds specific routes for this group.
func Routes(app *web.App, cfg Config) {
	const version = "v1"

	authen := mid.Authenticate(cfg.Log, cfg.AuthClient)
	ruleAny := mid.Authorize(cfg.Log, cfg.AuthClient, auth.RuleAny)
	ruleUserOnly := mid.Authorize(cfg.Log, cfg.AuthClient, auth.RuleUserOnly)
	ruleAuthorizeHome := mid.AuthorizeHome(cfg.Log, cfg.AuthClient, cfg.HomeBus)

	api := newAPI(homeapp.NewApp(cfg.HomeBus))
	app.Handle(http.MethodGet, version, "/homes", api.query, authen, ruleAny)
	app.Handle(http.MethodGet, version, "/homes/{home_id}", api.queryByID, authen, ruleAuthorizeHome)
	app.Handle(http.MethodPost, version, "/homes", api.create, authen, ruleUserOnly)
	app.Handle(http.MethodPut, version, "/homes/{home_id}", api.update, authen, ruleAuthorizeHome)
	app.Handle(http.MethodDelete, version, "/homes/{home_id}", api.delete, authen, ruleAuthorizeHome)
}
