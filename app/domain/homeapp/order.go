package homeapp

import (
	"github.com/baizhigit/go-service/business/api/order"
	"github.com/baizhigit/go-service/business/domain/homebus"
)

var defaultOrderBy = order.NewBy("home_id", order.ASC)

var orderByFields = map[string]string{
	"home_id": homebus.OrderByID,
	"type":    homebus.OrderByType,
	"user_id": homebus.OrderByUserID,
}
