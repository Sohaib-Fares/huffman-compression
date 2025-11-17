package huffman

import "container/heap"

type HuffmanNode struct {
	char      rune
	freq      int
	leftNode  *HuffmanNode
	rightNode *HuffmanNode
}

// To implement out tree we use a PriorityQueue with slice delcaration
type PriorityQueue []*HuffmanNode

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].freq < pq[j].freq
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*HuffmanNode))
}

func (pq *PriorityQueue) Pop() interface{} {

	// Basically slice the main PriorityQueue removing it's last element and returning it.
	old := *pq
	n := len(old)
	node := old[n-1]
	*pq = old[0 : n-1]

	return node
}

func BuildFrequencyMap(text string) map[rune]int {

	freqMap := make(map[rune]int)
	for _, char := range text {
		freqMap[char]++
	}
	return freqMap
}

func BuildHuffmanTree(freqMap map[rune]int) *HuffmanNode {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	for char, freq := range freqMap {
		node := &HuffmanNode{char: char, freq: freq}
		heap.Push(&pq, node)
	}

	for pq.Len() > 1 {
		leftNode := heap.Pop(&pq).(*HuffmanNode)
		rightNode := heap.Pop(&pq).(*HuffmanNode)

		parent := &HuffmanNode{
			char:      0, // internal nodes don't have a character
			freq:      leftNode.freq + rightNode.freq,
			leftNode:  leftNode,
			rightNode: rightNode,
		}
		heap.Push(&pq, parent)
	}

	return heap.Pop(&pq).(*HuffmanNode)
}

func BuildCodeTable(root *HuffmanNode) map[rune]string {
	codeTable := make(map[rune]string)
	var traverse func(*HuffmanNode, string)

	traverse = func(node *HuffmanNode, code string) {
		if node == nil {
			return
		}

		if node.leftNode == nil && node.rightNode == nil {
			codeTable[node.char] = code
			return
		}

		traverse(node.leftNode, code+"0")
		traverse(node.rightNode, code+"1")
	}

	traverse(root, "")
	return codeTable

}