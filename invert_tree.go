package main

import "fmt"

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

func (tn *TreeNode) ToString() string {
	toExplore := []*TreeNode{tn}
	leftToRight := []*TreeNode{}
	for len(toExplore) != 0 {
		selected := toExplore[0]
		toExplore = toExplore[1:]
		leftToRight = append(leftToRight, selected)
		if selected.Left != nil {
			toExplore = append(toExplore, selected.Left)
		}
		if selected.Right != nil {
			toExplore = append(toExplore, selected.Right)
		}
	}

	out := "["
	for i := 0; i < len(leftToRight); i++ {
		out = out + fmt.Sprintf("%d", leftToRight[i].Val)
		if i < len(leftToRight)-1 {
			out = out + ", "
		}
	}
	out = out + "]"
	return out
}

func NewBinaryTree(arr []int) *TreeNode {
	if len(arr) == 0 {
		return nil
	}
	root := TreeNode{Val: arr[0], Left: nil, Right: nil}
	toExpand := []*TreeNode{&root}
	for i := 1; i < len(arr); i++ {
		selectedParent := toExpand[0]
		newNode := &TreeNode{Val: arr[i], Left: nil, Right: nil}
		if i%2 == 1 {
			selectedParent.Left = newNode
		} else if i%2 != 1 {
			selectedParent.Right = newNode
			toExpand = toExpand[1:] // Pop selectedParent
		}
		toExpand = append(toExpand, newNode)
	}

	return &root
}

func invertNode(parent *TreeNode) *TreeNode {
	oldLeft := parent.Left
	parent.Left = parent.Right
	parent.Right = oldLeft
	return parent
}

func invertTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Left != nil || root.Right != nil {
		toExpand := []*TreeNode{root}
		for len(toExpand) > 0 {
			selectedParent := invertNode(toExpand[0])
			toExpand = toExpand[1:]
			if selectedParent.Right != nil {
				toExpand = append(toExpand, selectedParent.Right)
			}
			if selectedParent.Left != nil {
				toExpand = append(toExpand, selectedParent.Left)
			}
		}
	}
	return root
}

func main() {
	myBinaryTree := NewBinaryTree([]int{1, 2, 3, 4, 5})
	fmt.Println(myBinaryTree.ToString())
	fmt.Println(invertTree(myBinaryTree).ToString())

	myBinaryTree2 := NewBinaryTree([]int{5, 4, 3, 2, 1})
	fmt.Println(myBinaryTree2.ToString())
	fmt.Println(invertTree(myBinaryTree2).ToString())

	myBinaryTree3 := NewBinaryTree([]int{2, 1, 3})
	fmt.Println(myBinaryTree3.ToString())
	fmt.Println(invertTree(myBinaryTree3).ToString())
}
