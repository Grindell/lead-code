package twosum

func TwoSum(numbers []int, target int) []int {
	for j, v1 := range numbers {
		for k, v2 := range numbers[j+1:] {
			if v1+v2 == target {
				return []int{j, j + 1 + k}
			}
		}
	}
	return nil
}
