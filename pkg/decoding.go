package huffman

import "strings"

func decode(encoded string, root *HuffmanNode) string {
	if encoded == "" || root == nil {
		return ""
	}

	var decoded strings.Builder
	current := root

	for _, bit := range encoded {
		if bit == '0' {
			current = current.leftNode
		} else {
			current = current.rightNode
		}

		if current.leftNode == nil && current.rightNode == nil {
			decoded.WriteRune(current.char)
			current = root
		}

	}

	return decoded.String()
}
