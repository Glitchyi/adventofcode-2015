package main

import (
	"fmt"
	"math"
	"strconv"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}


func main() {
	dat, err := os.ReadFile("input")
    totalPaperArea:=0
    totalRibbonArea:=0
	check(err)
	input := strings.SplitN(string(dat), "\n", -1)
    for _,i := range input{
        nums := strings.SplitN(i, "x", -1)
        l,err:=strconv.ParseFloat(nums[0], 10)
        check(err)
        w,err:=strconv.ParseFloat(nums[1], 10)
        check(err)
        h,err:=strconv.ParseFloat(nums[2], 10)
        check(err)

        totalPaperArea += int( l*w*h/(math.Max(math.Max(l,w),h)) + 2*l*w + 2*w*h + 2*h*l )
        totalRibbonArea += int( 2*(l+w+h-(math.Max(math.Max(l,w),h))) + l*w*h )
        
    } 
	fmt.Println("The total paper for the elves is: ",totalPaperArea)
    fmt.Println("The total ribbon for the elves is: ",totalRibbonArea)
}

