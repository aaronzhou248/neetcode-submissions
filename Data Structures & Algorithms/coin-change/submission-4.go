func coinChange(coins []int, amount int) int {
    dp := make([]int, amount + 1) // this will be the minimum # of coins to create the sum at the given index.
	dp[0] = 1

	for i := range amount + 1 {
		if dp[i] == 0 {
			continue
		}
		for _, coin := range coins {
			if i + coin > amount {
				continue
			}
			if dp[i + coin] == 0 {
				dp[i + coin] = dp[i] + 1
			} else {
				dp[i + coin] = min(dp[i + coin], dp[i] + 1)
			}
		}
	}
	
	return dp[amount] - 1
}
