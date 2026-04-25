package database

import (
	"fmt"
	"log"

	"github.com/verdict/backend/internal/models"
)

func SeedTopics() {
	var count int64
	DB.Model(&models.Topic{}).Count(&count)
	if count > 0 {
		log.Println("Topics already seeded, skipping")
		return
	}

	// Re-defined topic list with a clean multi-level hierarchy
	// Level 0: Start
	// Level 1: Basics
	// Level 2: Techniques
	// Level 3: Intermediate
	// Level 4: Graphs & Trees
	// Level 5: Advanced
	// Level 6: Mastery
	topicList := []models.Topic{
		// Level 0
		{Name: "Arrays & Hashing", Slug: "implementation", Description: "The foundation of competitive programming", Icon: "⚙️", Order: 1, Color: "#6366f1", PositionX: 0, PositionY: 0},
		
		// Level 1
		{Name: "Two Pointers", Slug: "two-pointers", Description: "Linear traversal techniques", Icon: "👉", Order: 2, Color: "#f43f5e", PositionX: -300, PositionY: 150},
		{Name: "Prefix Sums", Slug: "prefix-sums", Description: "Range queries in O(1)", Icon: "📊", Order: 3, Color: "#ef4444", PositionX: 300, PositionY: 150},
		
		// Level 2
		{Name: "Binary Search", Slug: "binary-search", Description: "Master the O(log N) approach", Icon: "⚡", Order: 4, Color: "#ec4899", PositionX: -450, PositionY: 300},
		{Name: "Greedy", Slug: "greedy", Description: "Local optimality leads to global", Icon: "🎯", Order: 5, Color: "#a855f7", PositionX: -150, PositionY: 300},
		{Name: "Math", Slug: "math", Description: "Primes, GCD, and modular arithmetic", Icon: "🔢", Order: 6, Color: "#8b5cf6", PositionX: 150, PositionY: 300},
		{Name: "Stacks & Queues", Slug: "stacks-queues", Description: "Monotonic structures and simulation", Icon: "📚", Order: 9, Color: "#f59e0b", PositionX: 450, PositionY: 300},
		
		// Level 3
		{Name: "Sorting", Slug: "sorting", Description: "Efficient data organization", Icon: "🔍", Order: 7, Color: "#d946ef", PositionX: -450, PositionY: 450},
		{Name: "Strings", Slug: "strings", Description: "Pattern matching and hashing", Icon: "📝", Order: 8, Color: "#f97316", PositionX: -150, PositionY: 450},
		{Name: "Constructive", Slug: "constructive", Description: "Build solutions from scratch", Icon: "🧩", Order: 16, Color: "#0ea5e9", PositionX: 150, PositionY: 450},
		{Name: "DSU", Slug: "dsu", Description: "Connectivity and disjoint sets", Icon: "🔗", Order: 12, Color: "#14b8a6", PositionX: 450, PositionY: 450},
		
		// Level 4
		{Name: "Graphs", Slug: "graphs", Description: "BFS, DFS, and topological sort", Icon: "🕸️", Order: 10, Color: "#84cc16", PositionX: -200, PositionY: 600},
		{Name: "Trees", Slug: "trees", Description: "Hierarchical data processing", Icon: "🌳", Order: 11, Color: "#10b981", PositionX: 200, PositionY: 600},
		
		// Level 5
		{Name: "DP", Slug: "dp", Description: "State-based optimization", Icon: "🧠", Order: 13, Color: "#eab308", PositionX: -400, PositionY: 750},
		{Name: "Shortest Paths", Slug: "shortest-paths", Description: "Dijkstra and Bellman-Ford", Icon: "🛤️", Order: 14, Color: "#22c55e", PositionX: 0, PositionY: 750},
		{Name: "Segment Trees", Slug: "segment-trees", Description: "Advanced range query structures", Icon: "🏗️", Order: 15, Color: "#06b6d4", PositionX: 400, PositionY: 750},
		
		// Level 6
		{Name: "Bitmasks", Slug: "bitmasks", Description: "Efficient subset representation", Icon: "💾", Order: 17, Color: "#3b82f6", PositionX: -200, PositionY: 900},
		{Name: "Combinatorics", Slug: "combinatorics", Description: "Counting and permutations", Icon: "🎲", Order: 18, Color: "#6366f1", PositionX: 200, PositionY: 900},
	}

	for i := range topicList {
		DB.Create(&topicList[i])
	}

	// Second pass: Set Parent IDs for a clean logical flow
	setParent := func(childSlug, parentSlug string) {
		var parent, child models.Topic
		DB.Where("slug = ?", parentSlug).First(&parent)
		DB.Where("slug = ?", childSlug).First(&child)
		if parent.ID != 0 && child.ID != 0 {
			DB.Model(&child).Update("parent_id", parent.ID)
		}
	}

	// Defining the main path
	setParent("two-pointers", "implementation")
	setParent("prefix-sums", "implementation")
	
	setParent("binary-search", "two-pointers")
	setParent("greedy", "two-pointers")
	setParent("math", "prefix-sums")
	setParent("stacks-queues", "prefix-sums")
	
	setParent("sorting", "binary-search")
	setParent("strings", "greedy")
	setParent("constructive", "math")
	setParent("dsu", "stacks-queues")
	
	setParent("graphs", "strings")
	setParent("trees", "sorting")
	
	setParent("dp", "graphs")
	setParent("shortest-paths", "graphs")
	setParent("segment-trees", "trees")
	
	setParent("bitmasks", "dp")
	setParent("combinatorics", "dp")

	log.Println("✅ Seeded interactive roadmap topics")
}

func makeProblem(contestID int, index, name string, rating int, tags, diff string, order int) models.Problem {
	return models.Problem{
		CFContestID: contestID, CFIndex: index, Name: name, Rating: rating,
		Tags: tags, Difficulty: diff, Order: order,
		URL: fmt.Sprintf("https://codeforces.com/problemset/problem/%d/%s", contestID, index),
	}
}

func SeedProblems() {
	var count int64
	DB.Model(&models.Problem{}).Count(&count)
	if count > 0 {
		log.Println("Problems already seeded, skipping")
		return
	}

	sets := map[string][]models.Problem{
		"implementation": {
			makeProblem(1, "A", "Theatre Square", 800, "math,implementation", "easy", 1),
			makeProblem(4, "A", "Watermelon", 800, "math,brute force", "easy", 2),
			makeProblem(71, "A", "Way Too Long Words", 800, "strings,implementation", "easy", 3),
			makeProblem(231, "A", "Team", 800, "brute force,greedy", "easy", 4),
			makeProblem(158, "A", "Next Round", 800, "implementation", "easy", 5),
			makeProblem(282, "A", "Bit++", 800, "implementation", "easy", 6),
			makeProblem(263, "A", "Beautiful Matrix", 800, "implementation", "easy", 7),
			makeProblem(339, "A", "Helpful Maths", 800, "sortings,strings", "easy", 8),
			makeProblem(1560, "A", "Dislike of Threes", 800, "implementation", "easy", 9),
			makeProblem(1742, "B", "Increasing", 800, "sortings", "easy", 10),
		},
		"math": {
			makeProblem(1619, "B", "Squares and Cubes", 800, "math", "easy", 1),
			makeProblem(1352, "A", "Sum of Round Numbers", 800, "math", "easy", 2),
			makeProblem(1520, "B", "Ordinary Numbers", 800, "math,number theory", "easy", 3),
			makeProblem(1519, "B", "The Cake Is a Lie", 900, "math", "easy", 4),
			makeProblem(1541, "B", "Pleasant Pairs", 1200, "number theory", "medium", 5),
			makeProblem(1462, "C", "Unique Number", 1100, "math,greedy", "medium", 6),
			makeProblem(1348, "B", "Phoenix and Beauty", 1400, "constructive,math", "medium", 7),
			makeProblem(1294, "D", "MEX maximizing", 1300, "math,greedy", "medium", 8),
			makeProblem(1165, "D", "Almost All Divisors", 1400, "number theory", "hard", 9),
			makeProblem(1359, "C", "Mixing Water", 1700, "binary search,math", "hard", 10),
		},
		"greedy": {
			makeProblem(1353, "B", "Two Arrays And Swaps", 800, "greedy,sortings", "easy", 1),
			makeProblem(1490, "B", "Balanced Remainders", 1000, "greedy,math", "easy", 2),
			makeProblem(1399, "C", "Boats Competition", 1200, "brute force,greedy", "medium", 3),
			makeProblem(1520, "D", "Same Differences", 1200, "math,greedy", "medium", 4),
			makeProblem(1367, "C", "Social Distance", 1300, "greedy,math", "medium", 5),
			makeProblem(1385, "C", "Make It Good", 1200, "greedy", "medium", 6),
			makeProblem(1294, "C", "Product of Three Numbers", 1300, "greedy,number theory", "medium", 7),
			makeProblem(1399, "D", "Binary String To Subsequences", 1500, "greedy", "hard", 8),
			makeProblem(1343, "D", "Constant Palindrome Sum", 1700, "greedy", "hard", 9),
		},
		"binary-search": {
			makeProblem(1360, "D", "Buying Shovels", 1000, "math,number theory", "easy", 1),
			makeProblem(1324, "D", "Pair of Topics", 1400, "binary search,sortings", "medium", 2),
			makeProblem(1538, "C", "Number of Pairs", 1300, "binary search,math", "medium", 3),
			makeProblem(1486, "B", "Eastern Exhibition", 1500, "binary search,sortings", "medium", 4),
			makeProblem(1436, "C", "Binary Search", 1500, "binary search", "hard", 5),
		},
		"two-pointers": {
			makeProblem(1462, "A", "Favorite Sequence", 800, "two pointers", "easy", 1),
			makeProblem(1354, "B", "Ternary String", 1200, "two pointers", "medium", 2),
			makeProblem(1462, "D", "Add to Neighbour and Remove", 1400, "greedy,two pointers", "medium", 3),
			makeProblem(1498, "B", "Box Fitting", 1500, "greedy,binary search", "hard", 4),
		},
		"prefix-sums": {
			makeProblem(1398, "C", "Good Subarrays", 1300, "math,data structures", "medium", 1),
			makeProblem(1476, "B", "Inflation", 1300, "greedy,math", "medium", 2),
			makeProblem(1555, "C", "Coin Rows", 1300, "dp,prefix sums", "medium", 3),
			makeProblem(1472, "D", "Even-Odd Game", 1200, "greedy,sortings", "medium", 4),
		},
		"dp": {
			makeProblem(1475, "D", "Cleaning the Phone", 1400, "dp,sortings,greedy", "medium", 1),
			makeProblem(1372, "C", "Omkar and Baseball", 1500, "constructive,math", "medium", 2),
			makeProblem(1324, "E", "Sleeping Schedule", 1500, "dp", "medium", 3),
			makeProblem(1474, "C", "Array Destruction", 1700, "greedy,sortings", "hard", 4),
			makeProblem(1409, "E", "Two Platforms", 1800, "binary search,dp,sortings", "hard", 5),
			makeProblem(1525, "C", "Robot Collisions", 1800, "data structures,sortings", "hard", 6),
		},
		"graphs": {
			makeProblem(1365, "D", "Solve The Maze", 1500, "graphs,dfs", "medium", 1),
			makeProblem(1272, "E", "Nearest Opposite Parity", 1600, "graphs,bfs", "medium", 2),
			makeProblem(1037, "D", "Valid BFS?", 1600, "graphs,trees", "medium", 3),
			makeProblem(1385, "E", "Directing Edges", 1700, "graphs,dfs,topo sort", "hard", 4),
		},
		"strings": {
			makeProblem(1536, "B", "Prinzessin der Verurteilung", 1200, "brute force,strings", "medium", 1),
			makeProblem(1560, "D", "Make a Power of Two", 1200, "greedy,strings", "medium", 2),
			makeProblem(1535, "C", "Unstable String", 1400, "strings,dp", "medium", 3),
			makeProblem(1535, "D", "Playoff Tournament", 1700, "data structures,trees", "hard", 4),
		},
		"constructive": {
			makeProblem(1374, "C", "Move Brackets", 800, "greedy,strings", "easy", 1),
			makeProblem(1352, "B", "Same Parity Summands", 1000, "constructive,math", "easy", 2),
			makeProblem(1503, "A", "Balance the Bits", 1600, "constructive,greedy", "hard", 3),
		},
		"dsu": {
			makeProblem(1559, "D1", "Mocha and Diana (Easy)", 1400, "dsu,graphs,greedy", "medium", 1),
			makeProblem(1249, "B2", "Books Exchange (hard)", 1400, "dfs,dsu,math", "medium", 2),
			makeProblem(1513, "D", "GCD and MST", 1700, "dsu,graphs,number theory", "hard", 3),
		},
	}

	for slug, problems := range sets {
		var topic models.Topic
		if err := DB.Where("slug = ?", slug).First(&topic).Error; err != nil {
			continue
		}
		for i := range problems {
			problems[i].TopicID = topic.ID
		}
		DB.Create(&problems)
		log.Printf("Seeded %d problems for '%s'", len(problems), slug)
	}
}
