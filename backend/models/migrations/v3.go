package migrations

import "xorm.io/xorm"

func v3CreateCalendarAccount(engine *xorm.Engine) error {
	type CalendarAccount struct {
		UserID       int64  `xorm:"pk"`
		URL          string `xorm:"VARCHAR(2048) NOT NULL"`
		Username     string `xorm:"VARCHAR(255) NOT NULL"`
		Password     string `xorm:"VARCHAR(2048) NOT NULL"`
		CalendarPath string `xorm:"VARCHAR(2048) NOT NULL"`
		CreatedUnix  int64  `xorm:"created"`
		UpdatedUnix  int64  `xorm:"updated"`
	}
	return engine.Sync(new(CalendarAccount))
}
