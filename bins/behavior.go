package bins

func CloneLayout(input [][]string) [][]string {
	out := make([][]string, len(input))
	for i, row := range input {
		out[i] = append([]string(nil), row...)
	}
	return out
}
