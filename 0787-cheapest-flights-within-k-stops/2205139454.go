func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
    g := NewGraph(flights)
    inf := math.MaxInt / 2
    memo := make([][]int, n)
    
    for i := range memo {
        memo[i] = make([]int, k+2)
        for j := range memo[i] {
            memo[i][j] = -1
        }
    }

    ans := dfs(g, memo, src, dst, k+1, inf)

    if ans == inf {
        return -1
    }

    return ans
}

func dfs(g *Graph, memo [][]int, curr int, target int, depth int, inf int) int {
    if curr == target {
        return 0
    }

    if depth == 0 {
        return inf
    }

    if memo[curr][depth] != -1 {
        return memo[curr][depth]
    }

    ans := inf

    for v, wt := range g.adj[curr] {
        cost := dfs(g, memo, v, target, depth-1, inf)

        if cost != inf {
            ans = min(ans, wt+cost)
        }
    }

    memo[curr][depth] = ans

    return ans
}

type Graph struct {
    adj map[int]map[int]int
}

func NewGraph(graph [][]int) *Graph {
    adj := make(map[int]map[int]int)

    for _, node := range graph {
        u := node[0]
        v := node[1]
        wt := node[2]

        if _, ok := adj[u]; !ok {
            adj[u] = make(map[int]int)
        }

        adj[u][v] = wt
    }

    return &Graph{
        adj: adj,
    }
}
