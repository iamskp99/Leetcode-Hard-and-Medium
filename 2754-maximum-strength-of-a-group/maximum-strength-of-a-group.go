var ans int64;

func rec(i int,nums []int,res int64){
    if i == len(nums){
        ans = max(ans,res)
        return
    }
    rec(i+1,nums,res)
    if(res == -1000000000000000){
        rec(i+1,nums,int64(nums[i]))
    }else{
        rec(i+1,nums,res*int64(nums[i]))
    }
    return
}


func maxStrength(nums []int) int64 {
    ans = int64(nums[0])
    rec(0,nums,-1000000000000000)
    return ans
}