package migrations

import "xorm.io/xorm"

func v2CreateDiaryState(engine *xorm.Engine) error {
	type DiaryState struct {
		UserID      int64  `xorm:"pk"`
		Document    string `xorm:"TEXT NOT NULL"`
		CreatedUnix int64  `xorm:"created"`
		UpdatedUnix int64  `xorm:"updated"`
	}
	return engine.Sync(new(DiaryState))
}
