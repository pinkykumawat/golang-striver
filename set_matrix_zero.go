package main
import(
	"fmt"
)

func setZeros(matrix [][]int){
	var rowHasZero bool=false
	var colHasZero bool=false
	//set booleans
	for i:=0;i<len(matrix);i++{
		for j:=0;j<len(matrix[0]);j++{
			if(matrix[i][j]==0){
				if(i==0){
					rowHasZero=true
				}
				if(j==0){
					colHasZero=true
				}
				matrix[0][j]=0
				matrix[i][0]=0
			}
		}
	}
	fmt.Println(matrix,rowHasZero,colHasZero)

	//set sub matrix zeros
	for i:=1;i<len(matrix);i++{
		for j:=1;j<len(matrix[0]);j++{
			fmt.Println("value of i",i)
			fmt.Println("value of j",j)
			fmt.Println("value of matrix[i][j]",matrix[i][j])
			fmt.Println("value of matrix[0][j]",matrix[0][j])
			fmt.Println("value of matrix[i][0]",matrix[i][0])
			if(matrix[0][j]==0 || matrix[i][0]==0){
			matrix[i][j]=0
			}
		}
	}
	//set first row and col as zero
	if(rowHasZero==true){
		for j:=0;j<len(matrix[0]);j++{
			matrix[0][j]=0
		}
	}
	if(colHasZero==true){
		for i:=0;i<len(matrix);i++{
			matrix[i][0]=0
		}
	}
}

func main(){
	matrix:=[][]int{
		{1,1,2,1},
		{3,4,0,2},
		{0,3,1,5},
	}
	fmt.Println("Original matrix")
	fmt.Println(matrix)
	setZeros(matrix)
	fmt.Println("Modified matrix")
	fmt.Println(matrix)
}