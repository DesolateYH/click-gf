package main

import (
	"fmt"
	"github.com/go-vgo/robotgo"
	"time"
)

func main() {
	//UpdateSystemDate("2020-03-20 15:02:41.372")
	//dl()
	gf()
}

func dl() {
	for {
		time.Sleep(time.Millisecond * 100)
		//robotgo.KeyTap("CAPSLOCK")

		err := robotgo.MouseDown(`left`)
		if err != nil {
			panic(err)
		}

		time.Sleep(time.Millisecond * 50)

		err = robotgo.MouseUp(`left`)
		if err != nil {
			panic(err)
		}

	}
}

func gf() {
	var (
		sleep       int
		beginMinute int
	)

	fmt.Println("输入触发时分")
	_, err := fmt.Scanln(&beginMinute)
	if err != nil {
		fmt.Println(err)
		return
	}
	if beginMinute != 30 {
		fmt.Println("非排队时间, 请确认")
	}

	fmt.Println("输入延迟(ms)")
	_, err = fmt.Scanln(&sleep)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("开始执行")
	for {
		nowTime := time.Now()
		if nowTime.Minute() == beginMinute {
			sleepTime := time.Millisecond * time.Duration(sleep)
			time.Sleep(sleepTime)
			//robotgo.KeyTap("CAPSLOCK")

			err := robotgo.MouseDown(`left`)
			if err != nil {
				panic(err)
			}

			time.Sleep(time.Millisecond * 50)

			err = robotgo.MouseUp(`left`)
			if err != nil {
				panic(err)
			}

			fmt.Println("结束")
			break
		}
		time.Sleep(time.Millisecond * 10)
	}
}
