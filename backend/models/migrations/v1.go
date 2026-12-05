package migrations

import "xorm.io/xorm"

func v1CreateUsers(engine *xorm.Engine) error {
	type User struct {
		ID           int64  `xorm:"pk autoincr"`
		Login        string `xorm:"VARCHAR(32) NOT NULL UNIQUE"`
		PasswordHash string `xorm:"VARCHAR(60) NOT NULL"`
		CreatedUnix  int64  `xorm:"created"`
		UpdatedUnix  int64  `xorm:"updated"`
	}
	return engine.Sync(new(User))
}
