package sync

import (
	models "github.com/VikasMeshram2708/go-auth-app/internals/models/user"
	db "github.com/VikasMeshram2708/go-auth-app/internals/utils"
)

func SyncDB() {
	db.DB.AutoMigrate(&models.User{})
}
