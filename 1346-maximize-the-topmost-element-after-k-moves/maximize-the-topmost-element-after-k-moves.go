import (
    "fmt"
)
func maximumTop(nums []int, k int) int {
    // limit := k
    if len(nums) == 1 && k%2 == 1{
        return -1
    }

    flag := false
    if len(nums) == k{
        k = len(nums)-1
    }else if k > len(nums){
        k = len(nums)
    }else{
        k = k+1
        flag = true
    }

    i,ma := 0,-1
    for i < k{
        if flag == true && i == k-2{
            
        }else{
            ma = max(ma,nums[i])
        }
        i += 1
    }
    // fmt.Println("HHII",k)

    // if limit+1 < len(nums){
    //     fmt.Println(limit,nums[limit])
    //     ma = max(ma,nums[limit])
    // }
    return ma
}