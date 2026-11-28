package tools

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// RunPowerShell ينفذ أمراً في PowerShell ويعيد المخرجات النصية أو الخطأ
func RunPowerShell(command string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("الأمر فارغ، يرجى إدخال أمر صالح")
	}

	// نستخدم -NoProfile و -NonInteractive لتسريع التشغيل وتجنب التعليق التفاعلي
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", command)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	outStr := strings.TrimSpace(stdout.String())
	errStr := strings.TrimSpace(stderr.String())

	if err != nil {
		if errStr != "" {
			return outStr, fmt.Errorf("فشل تنفيذ أمر PowerShell: %w | التفاصيل: %s", err, errStr)
		}
		return outStr, fmt.Errorf("فشل تنفيذ أمر PowerShell: %w", err)
	}

	if outStr == "" && errStr != "" {
		return errStr, nil
	}

	return outStr, nil
}
