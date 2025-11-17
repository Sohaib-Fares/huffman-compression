package huffman

import "strings"

func Encode(text string) (string, map[rune]string, *HuffmanNode) {
	
	freqMap := BuildFrequencyMap(text)
	root := BuildHuffmanTree(freqMap)
	codeTable := BuildCodeTable(root)

	var encoded strings.Builder
	for _, char := range text {
		encoded.WriteString(codeTable[char])
	}

	return encoded.String(), codeTable, root

}
