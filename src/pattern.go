package main

func square(diagonal int) {
	/*
		square(4)
		output:
			****
			****
			****
			****
	*/

	for i := 0; i <= diagonal-1; i++ {
		for i := 0; i <= diagonal-2; i++ {
			print("*")
		}
		print("*", "\n")
	}

}
func rightAngleTriangle(base int) {
	/*
		input: base = 4
		output:
			*
			**
			***
			****
	*/
	for i := 0; i < base; i++ {
		for j := 0; j < i; j++ {
			print("*")
		}
		print("*", "\n")
	}
}

func triangle(base int) {
	/*
	   input: triange(4)
	   output:
	       *
	      * *
	     * * *
	    * * * *

	*/

	for i := 1; i <= base; i++ {
		space := base - i
		totla_space := ""

		for range space {
			totla_space += " "
		}
		total_stars := ""
		for range i {
			total_stars += "* "
		}
		print(totla_space, total_stars, "\n")
	}
}
