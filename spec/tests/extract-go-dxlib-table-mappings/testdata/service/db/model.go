package db

import (
	"github.com/donnyhardyanto/dxlib/databases/models"
	"github.com/donnyhardyanto/dxlib/types"
)

var Model = models.NewModelDB("shop", nil)

var Sales = models.NewModelDBSchema(Model, "Sales", 1)

var OldCrm = models.NewModelDBSchema(Model, "old__crm", 2)

var StockRoom = models.NewModelDBSchema(Model, "stock_room", 3)

var Public = models.NewModelDBSchema(Model, "public", 4)

var Orders = models.NewModelDBTable(Sales, "orders", 1, map[string]*models.ModelDBField{
	"id":        {Order: 1, Type: types.DataTypeBigSerial, IsPrimaryKey: true},
	"placed_on": {Order: 2, Type: types.DataTypeDate, IsNotNull: true},
}, models.ModelDBTDEConfig{})

var Contacts = models.NewModelDBTable(OldCrm, "contacts", 2, map[string]*models.ModelDBField{
	"id": {Order: 1, Type: types.DataTypeBigSerial, IsPrimaryKey: true},
}, models.ModelDBTDEConfig{})

var Shelves = models.NewModelDBTable(StockRoom, "shelves", 3, map[string]*models.ModelDBField{
	"id": {Order: 1, Type: types.DataTypeBigSerial, IsPrimaryKey: true},
}, models.ModelDBTDEConfig{})

var Visits = models.NewModelDBTable(OldCrm, "visits", 4, map[string]*models.ModelDBField{
	"id": {Order: 1, Type: types.DataTypeBigSerial, IsPrimaryKey: true},
}, models.ModelDBTDEConfig{})

var Settings = models.NewModelDBTable(Public, "settings", 5, map[string]*models.ModelDBField{
	"name": {Order: 1, Type: types.DataTypeString50, IsPrimaryKey: true},
}, models.ModelDBTDEConfig{})
