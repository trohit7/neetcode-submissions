func reverse(x int) int {
    const INT_MAX = 1<<31 - 1
    const INT_MIN = -1 << 31

    result := 0

    for x != 0 {
        digit := x % 10
        x /= 10

        // Check for overflow before result * 10 + digit
        if result > INT_MAX/10 || (result == INT_MAX/10 && digit > 7) {
            return 0
        }

        if result < INT_MIN/10 || (result == INT_MIN/10 && digit < -8) {
            return 0
        }

        result = result*10 + digit
    }

    return result
}
