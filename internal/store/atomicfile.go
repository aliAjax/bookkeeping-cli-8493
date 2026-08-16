package store

import (
	"fmt"
	"os"
	"path/filepath"
)

// atomicWriteFile 将 data 完整写入目标文件。它先写入同目录临时文件，完成
// 数据写入、权限设置和落盘后，再原子替换目标文件，避免进程中断时留下半个文件。
func atomicWriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := ensureDataDir(dir); err != nil {
		return err
	}

	tmpName, err := writeTempFile(dir, data)
	if err != nil {
		return err
	}
	defer removeTempFile(tmpName)

	if err := replaceTargetFile(tmpName, path); err != nil {
		return err
	}

	_ = syncDataDir(dir)
	return nil
}

func ensureDataDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建数据目录失败: %w", err)
	}
	return nil
}

func writeTempFile(dir string, data []byte) (string, error) {
	tmp, err := os.CreateTemp(dir, ".ledger-*.tmp")
	if err != nil {
		return "", fmt.Errorf("创建临时数据文件失败: %w", err)
	}

	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", fmt.Errorf("设置临时数据文件权限失败: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", fmt.Errorf("写入临时数据文件失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return "", fmt.Errorf("同步临时数据文件失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return "", fmt.Errorf("关闭临时数据文件失败: %w", err)
	}
	return tmp.Name(), nil
}

func replaceTargetFile(tmpName, path string) error {
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("替换数据文件失败: %w", err)
	}
	return nil
}

func removeTempFile(tmpName string) {
	_ = os.Remove(tmpName)
}

func syncDataDir(dir string) error {
	dirFile, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer dirFile.Close()
	return dirFile.Sync()
}
