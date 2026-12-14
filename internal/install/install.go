//go:build windows

package install

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func Run() error {
	// 1. Получаем путь к текущему .exe (и разворачиваем симлинки, если есть)
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("getting executable path: %w", err)
	}
	exePath, _ = filepath.EvalSymlinks(exePath)

	// 2. Определяем целевую директорию
	installDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "mem-manage")
	installDir = filepath.Clean(installDir) // Убираем возможные хвостовые слеши

	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return fmt.Errorf("creating install directory %s: %w", installDir, err)
	}

	// 3. Проверяем, не запущен ли уже бинарник из целевой папки
	if strings.EqualFold(filepath.Clean(filepath.Dir(exePath)), installDir) {
		// Уже там — пропускаем копирование
	} else {
		exeName := filepath.Base(exePath)
		// Форсируем имя mem-manage.exe, чтобы не зависеть от того, как назван файл
		if !strings.HasSuffix(strings.ToLower(exeName), ".exe") {
			exeName += ".exe"
		}

		tmpPath := filepath.Join(installDir, exeName+".new")
		dstPath := filepath.Join(installDir, exeName)

		src, err := os.Open(exePath)
		if err != nil {
			return fmt.Errorf("opening source executable: %w", err)
		}
		defer src.Close()

		dst, err := os.Create(tmpPath)
		if err != nil {
			return fmt.Errorf("creating temporary file %s: %w", tmpPath, err)
		}

		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("copying binary: %w", err)
		}
		dst.Close()

		if err := os.Rename(tmpPath, dstPath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("renaming %s to %s: %w", tmpPath, dstPath, err)
		}
		exePath = dstPath
	}

	// 4. Открываем реестр
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("opening registry key HKCU\\Environment: %w", err)
	}
	defer k.Close()

	// 5. Читаем PATH (важно различать "нет ключа" и "ошибка доступа")
	pathVal, _, err := k.GetStringValue("PATH")
	if err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("reading PATH from registry: %w", err)
	}

	// 6. Проверяем, есть ли уже папка в PATH
	alreadyPresent := false
	for _, p := range strings.Split(pathVal, ";") {
		// Очищаем от пробелов, слешей и сравниваем без учета регистра
		if strings.EqualFold(filepath.Clean(strings.TrimSpace(p)), installDir) {
			alreadyPresent = true
			break
		}
	}

	if alreadyPresent {
		fmt.Printf("Binary: %s\n", exePath)
		fmt.Printf("PATH:   уже содержит этот каталог, ничего не менял\n")
	} else {
		// 7. Безопасно добавляем в PATH
		var newPath string
		if strings.TrimSpace(pathVal) == "" {
			newPath = installDir
		} else if strings.HasSuffix(strings.TrimSpace(pathVal), ";") {
			newPath = pathVal + installDir
		} else {
			newPath = pathVal + ";" + installDir
		}

		// ВАЖНО: используем SetExpandStringValue, а не SetStringValue!
		if err := k.SetExpandStringValue("PATH", newPath); err != nil {
			return fmt.Errorf("setting PATH in registry: %w", err)
		}
		fmt.Printf("Binary: %s\n", exePath)
		fmt.Printf("PATH:   добавлен %s\n", installDir)
	}

	fmt.Println("Откройте новый терминал, чтобы изменения вступили в силу.")
	return nil
}
