func reverseBits(n int) int {
    result := 0

    for i := 0; i < 32; i++ {
        lastBit := n & 1

        result = (result << 1) | lastBit

        n >>= 1
    }

    return result
}
