package main

import "fmt"

func insert(arr []int,ind int,val int)[]int{
	arr= append(arr,0)
	for i:=len(arr)-1;i>ind;i--{
		arr[i]=arr[i-1]
	}
	arr[ind]=val
	return arr
}

func delete(arr []int,ind int)[]int{
	for i:=ind;i<len(arr)-1;i++{
		arr[i]=arr[i+1]
	}
	return arr[:len(arr)-1]
}


func main(){
	arr:=[]int{1,2,3,4,5,6}
	arr=insert(arr,5,10)
	fmt.Println(arr)

	arr=delete(arr,6)
	fmt.Println(arr)
}