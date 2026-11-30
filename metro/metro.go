package main

import (
	"fmt"
	"github.com/youngzhu/godate"
)

const (
	unitCost = 6.0 // 单价
	/*
		35 190
		45 210
		60 270
		90 390
	*/
	fixedCost = 100.0 // 次卡月花费
)

type TimedTicket struct {
	times int     // 次数
	price float64 // 价格
}

var timedTickets = []TimedTicket{
	{35, 190},
	{45, 210},
	{60, 270},
	{90, 390},
}

func (ticket TimedTicket) averagePrice() {
	avg := ticket.price / float64(ticket.times)
	fmt.Printf("次卡%d次，价格%.2f，平均单价%.2f\n", ticket.times, ticket.price, avg)
}

func main() {
	println("接下来一周，哪天买次票最划算？")
	today := godate.Today()

	// 当天不算
	for i := 1; i < 7; i++ {
		date, _ := today.AddDay(i)
		workdays := workdaysInFollowingMonth(date)
		/*
			const unitCost  = 6.0   // 单价
			days = 10
			cost := unitCost * days * 2
			cost 为什么是int类型，而不是 float？
		*/
		times := workdays * 2.0
		cost := unitCost * times
		//println(date.String(), "一个月内工作日天数:", workdays, "总价:", cost, "次卡:", fixedCost, "划算:", cost > fixedCost)
		fmt.Printf("%s一个月内工作日天数:%.1f, 次数: %v, 总价:%.2f, 次卡:%.2f, 划算:%v\n",
			date, workdays, times, cost, fixedCost, cost > fixedCost)
	}

	for _, ticket := range timedTickets {
		ticket.averagePrice()
	}
}

func workdaysInFollowingMonth(from godate.Date) float64 {
	var workdays float64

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
	//godate.MustDate(2026, 12, 7),
}

func Contains(slice []godate.Date, target godate.Date) bool {
	for _, v := range slice {
		if v.IsTheSameDay(target) {
			return true
		}
	}
	return false
}
