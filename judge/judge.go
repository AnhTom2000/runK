package judge

import (
	"fmt"
	"os"
	"path/filepath"
	"runK/cgroups/res"
	"runK/constant"
	"runK/container"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"
)

func Judge(cfg *JudgeConfig) *JudgeResult {

	log.Infof("========== Starting Judge ==========")
	log.Infof("Container: %s, Language: %s", cfg.ContainerID, cfg.Language)
	log.Infof("TimeLimit: %ds, MemoryLimit: %s", cfg.TimeLimit, cfg.MemoryLimit)

	result := &JudgeResult{
		TotalCases: len(cfg.TestCases),
	}
	// 准备宿主机工作目录
	hostWorkDir := filepath.Join("/tmp/runK/judge", cfg.ContainerID)

	os.RemoveAll(hostWorkDir)
	if err := os.MkdirAll(hostWorkDir, constant.Perm0777); err != nil {
		result.Status = "SE"
		result.Message = "Create workspace failed: " + err.Error()
		return result
	}
	// defer os.RemoveAll(hostWorkDir)

	// 把测试用例和源代码写入到宿主机工作目录
	log.Infof("Preparing workspace %s...", hostWorkDir)
	if err := PrepareWorkspace(hostWorkDir, cfg.Language, cfg.SourceCode, cfg.TestCases); err != nil {
		result.Status = "SE"
		result.Message = "Prepare workspace failed: " + err.Error()
		return result
	}
	volume := fmt.Sprintf("%s:/code", hostWorkDir)
	log.Infof("Volume mapping: %s", volume)

	resouceCfg := &res.ResourceConfig{
		MemoryLimit: cfg.MemoryLimit,
		// CpuCfsQuota: cfg.TimeLimit,
	}

	log.Infof("Memory limit: %s,Time Limit: %d ms", cfg.MemoryLimit, cfg.TimeLimit*1000)

	log.Infof("Creating container workspace...")
	container.NewWorkSpace(cfg.ContainerID, cfg.ImageName, volume)
	defer func() {
		log.Info("Cleaning up...")
		// 清理容器工作空间
		container.DeleteWorkSpace(cfg.ContainerID, volume)
		container.DeleteContainerInfo(cfg.ContainerID)

		// 清理宿主机工作目录
		os.RemoveAll(hostWorkDir)
		log.Info("Cleanup completed")
	}()
	// 启动容器环境
	log.Infof("Running Container...")
	containerTimeout := cfg.TimeLimit*len(cfg.TestCases) + 10
	err := RunInContainer(cfg.ContainerID, cfg.ImageName, volume, resouceCfg, containerTimeout)
	if err != nil {
		if strings.Contains(err.Error(), "TLE") {
			result.Status = "TLE"
			result.Message = "Container timeout"
			return result
		}
		result.Status = "RE"
		result.Message = "Runtime Error: " + err.Error()
		return result
	}
	log.Info("Checking compile result...")
	status := readStatus(hostWorkDir)
	if status == "CE" {
		compileLog := readCompileLog(hostWorkDir)
		result.Status = "CE"
		result.Message = "Compilation Error:\n" + compileLog
		log.Warn("Result: Ce (Compilation Error)")
		return result
	}
	log.Info("Checking test results")
	testCaseResult := checkResults(hostWorkDir, cfg.TestCases)
	// if err != nil {
	// 	result.Status = "SE"
	// 	result.Message = "Check results failed: " + err.Error()
	// 	return result
	// }

	result.Details = testCaseResult

	passedCount := 0

	for _, cr := range testCaseResult {
		switch cr.Status {
		case "AC":
			passedCount++
		case "TLE":
			result.Status = "TLE"
			result.Message = fmt.Sprintf("Time Limit Exceeded at case #%d", cr.CaseID)
			result.PassedCases = passedCount
			log.Warnf("Result: TLE at case #%d", cr.CaseID)
			return result
		case "RE":
			result.Status = "RE"
			result.Message = fmt.Sprintf("Run Time Exceeded at case #%d", cr.CaseID)
			result.PassedCases = passedCount
			log.Warnf("Result: RE at case #%d", cr.CaseID)
			return result
		case "WA":
			result.Status = "WA"
			result.Message = fmt.Sprintf("Wrong Answer. Passed %d/%d.\n%s", passedCount, len(cfg.TestCases), fmt.Sprintf("Case #%d:\nExpected:\n%s\n\nActual:\n%s",
				cr.CaseID, cr.Expected, cr.Actual))
			log.Warnf("Result: WA at case #%d", cr.CaseID)
			return result
		}
	}

	result.PassedCases = passedCount

	if passedCount == len(cfg.TestCases) {
		result.Status = "AC"
		result.Message = fmt.Sprintf("Accepted! All %d test cases passed.", passedCount)
		log.Info("Result: AC ✅")
	}

	log.Info("==========Judge Completed==========")

	return result
}

func readStatus(workDir string) string {
	statusPath := filepath.Join(workDir, "status")
	data, err := os.ReadFile(statusPath)
	if err != nil {
		log.Errorf("read status file failed: %v", err)
		return ""
	}
	return strings.TrimSpace(string(data))
}

func readCompileLog(workDir string) string {
	logPath := filepath.Join(workDir, "compile.log")
	data, err := os.ReadFile(logPath)
	if err != nil {
		log.Errorf("read compileLog file failed: %v", err)
	}
	return strings.TrimSpace(string(data))
}

func checkResults(workDir string, testCases []TestCase) []TestCaseResult {
	log.Infof("len testCases: %d", len(testCases))
	results := make([]TestCaseResult, 0, len(testCases))
	for i := range testCases {
		caseID := i + 1
		result := TestCaseResult{
			CaseID:   caseID,
			Expected: strings.TrimSpace(testCases[i].Output),
		}

		// 读取单个测试用例输出
		outPath := filepath.Join(workDir, fmt.Sprintf("%d.out", caseID))
		data, err := os.ReadFile(outPath)
		if err != nil {
			result.Status = "RE"
			result.Actual = ""
		} else {
			result.Actual = strings.TrimSpace(string(data))
		}

		// 读取单个测试用例错误输出
		errorPath := filepath.Join(workDir, fmt.Sprintf("%d.err", caseID))
		errData, _ := os.ReadFile(errorPath)
		result.Stderr = strings.TrimSpace(string(errData))

		// 读取单个测试用例退出码
		exitPath := filepath.Join(workDir, fmt.Sprintf("%d.exit", caseID))
		exit, _ := os.ReadFile(exitPath)
		exitCode, _ := strconv.Atoi(strings.TrimSpace(string(exit)))

		if exitCode == 124 {
			result.Status = "TLE"
			log.Infof("Case #%d: TLE (timeout)", caseID)
		} else if exitCode != 0 {
			result.Status = "RE"
			log.Infof("Case #%d: RE (exit code %d)", caseID, exitCode)
		} else if result.Expected == result.Actual {
			result.Status = "AC"
			log.Infof("Case #%d: AC", caseID)
		} else {
			result.Status = "WA"
			log.Infof("Case #%d: WA - expected='%s', actual='%s'", caseID, result.Expected, result.Actual)
		}

		results = append(results, result)
		log.Infof("Case #%d: %s", caseID, result.Status)
	}
	return results
}
