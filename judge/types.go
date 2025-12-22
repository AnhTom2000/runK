package judge

import "time"

// TestCase测试用例
type TestCase struct {
	Input  string `json:"input"`  // 标准输入内容
	Output string `json:"output"` // 期望输出内容
}

// TestCaseResult 单个测试用例的判定结果
type TestCaseResult struct {
	CaseID   int           // 用例编号
	Status   string        // AC/WA/TLE/RE
	Expected string        // 期望输出
	Actual   string        // 实际输出
	Stderr   string        // 标准错误
	Time     time.Duration // 耗时
}

// JudgeResult 最终评测结果
type JudgeResult struct {
	Status      string           // AC/WA/CE/RE/TLE/SE
	Message     string           // 详细信息
	UsedTime    string           // 最大耗时
	PassedCases int              // 通过用例数
	TotalCases  int              // 总用例数
	Details     []TestCaseResult // 每个用例的详情
}

// JudgeConfig 评测配置
type JudgeConfig struct {
	Language    string     // c/cpp/go/java/python
	SourceCode  string     // 源代码
	TestCases   []TestCase // 测试用例
	TimeLimit   int        // 时间限制（秒）
	MemoryLimit string     // 内存限制（如 "64m"）
	ContainerID string     // 容器ID
	ImageName   string     // 镜像名称
}
