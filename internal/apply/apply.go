package apply

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Runner interface {
	Run(name string, args []string, env []string) error
}

type SystemRunner struct{}

func (SystemRunner) Run(name string, args []string, env []string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = append([]string{}, env...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func Flush(r Runner, prompt bool) error {
	env := []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=" + os.Getenv("LANG")}
	cacheArgs := []string{"-n", "/usr/bin/dscacheutil", "-flushcache"}
	killArgs := []string{"-n", "/usr/bin/killall", "-HUP", "mDNSResponder"}
	if prompt {
		cacheArgs = []string{"-p", "管理者の承認が必要です。パスワードを入力してください:", "/usr/bin/dscacheutil", "-flushcache"}
		killArgs = []string{"-p", "管理者の承認が必要です。パスワードを入力してください:", "/usr/bin/killall", "-HUP", "mDNSResponder"}
	}
	if err := r.Run("/usr/bin/sudo", cacheArgs, env); err != nil {
		return err
	}
	if err := r.Run("/usr/bin/sudo", killArgs, env); err != nil {
		return err
	}
	return nil
}

func Remove(r Runner, name string) error {
	if strings.Contains(name, "/") || name == "." || name == ".." {
		return errors.New("不正な設定名です")
	}
	path := filepath.Join("/private/etc/resolver", name)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("設定を読めません: %w", err)
	}
	if err := r.Run("/usr/bin/sudo", []string{"/bin/rm", "--", path}, cleanEnv()); err != nil {
		return err
	}
	_ = data
	return nil
}

func Write(r Runner, name string, data []byte, existed bool) error {
	if strings.Contains(name, "/") || name == "." || name == ".." {
		return errors.New("不正なドメイン名です")
	}
	if _, err := os.Lstat("/private/etc/resolver"); os.IsNotExist(err) {
		if err := r.Run("/usr/bin/sudo", []string{"/bin/mkdir", "-m", "0755", "/private/etc/resolver"}, cleanEnv()); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	tempUser, err := os.CreateTemp("", ".macresolver-*")
	if err != nil {
		return err
	}
	defer os.Remove(tempUser.Name())
	if err := os.Chmod(tempUser.Name(), 0600); err != nil {
		tempUser.Close()
		return err
	}
	if _, err := tempUser.Write(data); err != nil {
		tempUser.Close()
		return err
	}
	if err := tempUser.Close(); err != nil {
		return err
	}
	tmpRoot := "/private/etc/.macresolver-" + filepath.Base(tempUser.Name())
	if err := r.Run("/usr/bin/sudo", []string{"/usr/bin/install", "-m", "0644", "-o", "root", "-g", "wheel", tempUser.Name(), tmpRoot}, cleanEnv()); err != nil {
		os.Remove(tempUser.Name())
		return err
	}
	target := filepath.Join("/private/etc/resolver", name)
	args := []string{"/bin/mv", "-f", tmpRoot, target}
	if !existed {
		args = []string{"/bin/mv", "-n", tmpRoot, target}
	}
	if err := r.Run("/usr/bin/sudo", args, cleanEnv()); err != nil {
		return err
	}
	return nil
}

func cleanEnv() []string {
	lang := os.Getenv("LANG")
	if lang == "" {
		lang = "C"
	}
	return []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=" + lang}
}
