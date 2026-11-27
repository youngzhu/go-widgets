package main

import "github.com/youngzhu/godate"

const (
	unitCost  = 6   // 单价
	fixedCost = 100 // 次卡月花费
)

func main() {
	println("接下来一周，哪天买次票最划算？")
	// 当天不算
	for i := 1; i < 7; i++ {
		date, _ := godate.Today().AddDay(i)
		workdays := workdaysInFollowingMonth(date)
		cost := workdays * 2 * unitCost
		println(date.String(), "一个月内工作日天数:", workdays, "总价:", cost, "次卡:", fixedCost, "划算:", cost > fixedCost)
	}
}

func workdaysInFollowingMonth(from godate.Date) int {
	var workdays int

	for i := 0; i < 30; i++ {
		date, _ := from.AddDay(i)
		if !Contains(holidays, date) && date.IsWorkday() {
			workdays++
		}
	}

	return workdays
}

// 休假日期
var holidays = []godate.Date{
	godate.MustDate(2026, 12, 4),
	godate.MustDate(2026, 12, 7),
}

func Contains(slice []godate.Date, target godate.Date) bool {
	for _, v := range slice {
		if v.IsTheSameDay(target) {
			return true
		}
	}
	return false
}
