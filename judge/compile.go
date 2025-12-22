package judge

import (
	"fmt"
	"os"
	"path/filepath"
	"runK/constant"

	log "github.com/sirupsen/logrus"
)

// 在宿主机上准备工作目录，通过volume挂载到容器中
func PrepareWorkspace(hostWorkDir, language, sourceCode string, testCases []TestCase) error {
	// 创建工作目录
	if err := os.MkdirAll(hostWorkDir, constant.Perm0777); err != nil {
		log.Errorf("mkdir workspace %s failed: %v", hostWorkDir, err)
		return err
	}
	if err := writeSourceCode(hostWorkDir, language, sourceCode); err != nil {
		return err
	}
	if err := writeTestCases(hostWorkDir, testCases); err != nil {
		return err
	}
	if err := writeJudgeScript(hostWorkDir, language, len(testCases)); err != nil {
		return err
	}
	return nil
}

// 将用户代码写入到工作目录文件中
func writeSourceCode(workDir string, language string, sourceCode string) error {
	var fileName string
	switch language {
	case "c":
		fileName = "main.c"
	case "cpp":
		fileName = "main.cpp"
	case "java":
		fileName = "Main.java"
	case "go":
		fileName = "main.go"
	case "python":
		fileName = "main.py"
	default:
		return fmt.Errorf("unsupported language: %s", language)
	}

	filePath := filepath.Join(workDir, fileName)
	if err := os.WriteFile(filePath, []byte(sourceCode), constant.Perm0644); err != nil {
		log.Errorf("write source code failed: %v", err)
		return err
	}

	log.Infof("Source code written to %s", filePath)
	return nil
}

// 将测试用例写入到单独文件
func writeTestCases(workDir string, testCases []TestCase) error {
	for i, tc := range testCases {
		caseId := i + 1
		// 写入输入文件1.in,2.in,...
		inPath := filepath.Join(workDir, fmt.Sprintf("%d.in", caseId))
		if err := os.WriteFile(inPath, []byte(tc.Input), constant.Perm0644); err != nil {
			return fmt.Errorf("write %d.in failed: %v", caseId, err)
		}

		// 写入标准答案文件：1.ans,2.ans
		ansPath := filepath.Join(workDir, fmt.Sprintf("%d.ans", caseId))
		if err := os.WriteFile(ansPath, []byte(tc.Output), constant.Perm0644); err != nil {
			return fmt.Errorf("write %d.ans failed: %v", caseId, err)
		}
	}
	log.Infof("test case written to %s", workDir)
	return nil
}

// 写入运行脚本
func writeJudgeScript(workDir, language string, caseCount int) error {
	var compileCmd, runCmd string

	switch language {
	case "c":
		compileCmd = "gcc /code/main.c -o /code/main -O2"
		runCmd = "/code/main"
	case "cpp":
		compileCmd = "g++ /code/main.cpp -o /code/main -O2"
		runCmd = "/code/main"
	case "go":
		compileCmd = "cd /code && go build -o main main.go"
		runCmd = "/code/main"
	case "java":
		compileCmd = "cd /code && javac Main.java"
		runCmd = "cd /code && java Main"
	case "python":
		compileCmd = "python3 -m py_compile /code/main.py"
		runCmd = "python3 /code/main.py"
	}
	script := generateJudgeScript(compileCmd, runCmd, caseCount)
	scriptPath := filepath.Join(workDir, "run.sh")
	if err := os.WriteFile(scriptPath, []byte(script), constant.Perm0755); err != nil {
		log.Error("write run.sh script failed: %v", err)
		return err
	}
	log.Infof("run.sh written to %s", scriptPath)
	return nil
}

func generateJudgeScript(compileCmd, runCmd string, caseCount int) string {
	return fmt.Sprintf(`#!/bin/sh

# 编译阶段
echo "Compiling..." > /code/compile.log
%s >> /code/compile.log 2>&1
COMPILE_STATUS=$?

if [ $COMPILE_STATUS -ne 0 ]; then
    echo "CE" > /code/status
    echo "Compile failed with exit code $COMPILE_STATUS" >> /code/compile.log
    exit 0
fi

echo "Compile success" >> /code/compile.log

# 运行每个测试用例
i=1
while [ $i -le %d ]; do
    IN_FILE="/code/${i}.in"
    OUT_FILE="/code/${i}.out"
    ERR_FILE="/code/${i}.err"
    EXIT_FILE="/code/${i}.exit"
    
    if [ -f "$IN_FILE" ]; then
        %s < "$IN_FILE" > "$OUT_FILE" 2> "$ERR_FILE"
        echo $? > "$EXIT_FILE"
    fi
    
    i=$((i + 1))
done

echo "DONE" > /code/status
`, compileCmd, caseCount, runCmd)
}
