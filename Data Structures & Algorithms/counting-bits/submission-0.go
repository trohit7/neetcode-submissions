
func countBits(n int) []int {
    output := make([]int, n+1)

    for i := 1; i <= n; i++ {
        output[i] = output[i/2] + i%2
    }

    return output
}
