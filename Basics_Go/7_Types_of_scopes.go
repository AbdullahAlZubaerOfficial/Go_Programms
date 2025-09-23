package main

import "fmt"

//  Package Scope: এখানে ডিফাইন করা ভ্যারিয়েবলগুলো পুরো প্যাকেজ জুড়ে এক্সেস করা যায়
var (
	a = 20
	b = 30
)

func main() {

	//  Function Scope (Local to main function)
	x := 18

	if x >= 18 {
		//  Block Scope (Local to this if block)
		p := 10
		fmt.Println("I'm matured boy")
		fmt.Println("I've", p, "girlfriends")
	}

	// এখানে p অ্যাক্সেস করা যাবে না , কারণ এটা শুধু if ব্লকের ভেতরেই ছিল
	// fmt.Println(p)  -> Error
}



/*
📌 তিন ধরণের Scope (Go তে):

1. Global/Package Scope:
   - যেসব ভ্যারিয়েবল function-এর বাইরে declare করা হয়।
   - এগুলো পুরো প্যাকেজে ব্যবহার করা যায়।
   উদাহরণ: a, b

2. Local/Function Scope:
   - ফাংশনের ভেতরে declare করা ভ্যারিয়েবল।
   - শুধু সেই ফাংশনের ভেতরেই অ্যাক্সেস করা যায়।
   উদাহরণ: x

3. Block Scope:
   - if, for, switch, ইত্যাদি ব্লকের ভেতরে declare করা ভ্যারিয়েবল।
   - শুধু সেই ব্লকের ভেতরে কাজ করবে।
   উদাহরণ: p
*/
