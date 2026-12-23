// Command macresolver is the entry point for managing /etc/resolver files.
package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/haruyuki-16278/macresolver/internal/apply"
	"github.com/haruyuki-16278/macresolver/internal/backup"
	"github.com/haruyuki-16278/macresolver/internal/check"
	"github.com/haruyuki-16278/macresolver/internal/cli"
	"github.com/haruyuki-16278/macresolver/internal/resolverfile"
)

var (
	version = "0.1.0"
	commit  = "unknown"
	date    = "2026-12-22"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, errOut *os.File) int {
	if os.Geteuid() == 0 {
		fmt.Fprintln(errOut, "sudo を付けずに実行してください。必要なときだけ管理者の承認を求めます")
		return 2
	}
	cmd, err := cli.ParseArgs(args)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if cmd.Name == "help" {
		fmt.Fprint(out, helpText)
		return 0
	}
	if cmd.Name == "version" {
		fmt.Fprintf(out, "macresolver %s (commit %s, %s)\n", version, commit, date)
		return 0
	}
	if len(args) == 0 {
		if !terminal(os.Stdin) {
			fmt.Fprint(out, helpText)
			return 2
		}
		return runMenu(out, errOut)
	}

	switch cmd.Name {
	case "list":
		return runList(out, errOut)
	case "check":
		if len(cmd.Args) != 1 {
			fmt.Fprintln(errOut, "ホスト名を指定してください")
			return 2
		}
		return runCheck(cmd.Args[0], out, errOut)
	case "add":
		if len(cmd.Args) < 2 {
			fmt.Fprintln(errOut, "ドメインと DNS サーバーを指定してください")
			return 2
		}
		return runAdd(cmd, out, errOut)
	case "remove":
		if len(cmd.Args) != 1 {
			fmt.Fprintln(errOut, "削除する設定名を指定してください")
			return 2
		}
		return runRemove(cmd, out, errOut)
	case "restore":
		if len(cmd.Args) != 1 {
			fmt.Fprintln(errOut, "復元する設定名を指定してください")
			return 2
		}
		return runRestore(cmd, out, errOut)
	case "flush":
		if err := apply.Flush(apply.SystemRunner{}, terminal(os.Stdin)); err != nil {
			fmt.Fprintln(errOut, "設定は変更していません。キャッシュ消去に失敗しました")
			return 4
		}
		fmt.Fprintln(out, "DNS キャッシュを消去しました")
		return 0
	default:
		fmt.Fprintln(errOut, "不正なサブコマンドです")
		return 2
	}
}

const helpText = `使い方:
  macresolver
  macresolver list
  macresolver add <ドメイン> <DNSサーバー>... [--port N] [--yes] [--force]
  macresolver remove <名前> [--yes]
  macresolver restore <名前> [--yes]
  macresolver check <ホスト名>
  macresolver flush
  macresolver --help
  macresolver --version

オプションは位置引数の前後に指定できます。
`

func terminal(file *os.File) bool {
	fi, err := file.Stat()
	if err != nil {
		return false
	}
	if fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	var attrs syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&attrs)))
	return errno == 0
}

func runMenu(out, errOut *os.File) int {
	fmt.Fprintln(out, "macresolver - ドメインごとの DNS 設定（/etc/resolver）")
	_ = runList(out, errOut)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "操作を番号で選んでください:")
	fmt.Fprintln(out, "  1) 追加・変更")
	fmt.Fprintln(out, "  2) 削除")
	fmt.Fprintln(out, "  3) 動作確認")
	fmt.Fprintln(out, "  4) バックアップから元に戻す")
	fmt.Fprintln(out, "  5) DNS キャッシュを消去")
	fmt.Fprintln(out, "  0) 終了")
	fmt.Fprint(out, "番号: ")
	var n int
	if _, err := fmt.Fscan(os.Stdin, &n); err != nil {
		return 0
	}
	switch n {
	case 0:
		return 0
	case 1:
		fmt.Fprint(out, "ドメイン名: ")
		var domain string
		if _, err := fmt.Fscan(os.Stdin, &domain); err != nil {
			return 0
		}
		fmt.Fprint(out, "DNS サーバーの IP アドレス: ")
		var server string
		if _, err := fmt.Fscan(os.Stdin, &server); err != nil {
			return 0
		}
		return runAdd(cli.Command{Name: "add", Args: []string{domain, server}, Port: 53, Yes: false}, out, errOut)
	default:
		fmt.Fprintln(out, "この操作はコマンドで実行してください")
		return 0
	}
}

func runList(out, errOut *os.File) int {
	dir := "/private/etc/resolver"
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		fmt.Fprintln(out, "設定はありません")
		return 0
	}
	if err != nil {
		fmt.Fprintln(errOut, "設定ディレクトリを読み取れませんでした")
		return 1
	}
	found := false
	fmt.Fprintln(out, "ファイル名\t実効ドメイン\tDNSサーバー（ポート）\t種類")
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			fmt.Fprintf(out, "%s\t注意: シンボリックリンク\n", entry.Name())
			found = true
			continue
		}
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			fmt.Fprintf(out, "%s\t注意: 読めません\n", entry.Name())
			found = true
			continue
		}
		cfg, err := resolverfile.Parse(entry.Name(), data)
		if err != nil {
			fmt.Fprintf(out, "%s\t注意: 解釈できません\n", entry.Name())
			found = true
			continue
		}
		kind := "手動設定"
		if cfg.Managed {
			kind = "macresolver"
		}
		servers := strings.Join(cfg.Servers, ", ")
		if cfg.Nameserverless {
			servers = "127.0.0.1（この Mac 自身）"
		}
		fmt.Fprintf(out, "%s\t%s\t%s（%d）\t%s\n", entry.Name(), cfg.EffectiveDomain, servers, cfg.Port, kind)
		found = true
	}
	if !found {
		fmt.Fprintln(out, "設定はありません")
	}
	return 0
}

func runCheck(host string, out, errOut *os.File) int {
	domain, err := normalizeCheckHost(host)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	fmt.Fprintln(out, "ディスク上の設定:")
	runList(out, errOut)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "macOS が使っている設定:")
	scutil, scutilErr := exec.Command("/usr/sbin/scutil", "--dns").Output()
	if scutilErr != nil {
		fmt.Fprintln(out, "scutil --dns を実行できませんでした")
	} else {
		resolvers, parseErr := check.ParseScutil(string(scutil))
		if parseErr != nil {
			fmt.Fprintln(out, "scutil --dns の出力を解釈できませんでした")
		} else {
			for _, resolver := range resolvers {
				if resolver.MDNS {
					continue
				}
				if domainMatches(domain, resolver.Domain) {
					fmt.Fprintf(out, "  %s → %s（%d）\n", resolver.Domain, strings.Join(resolver.Servers, ", "), resolver.Port)
				}
			}
		}
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "名前解決の結果:")
	result, cacheErr := exec.Command("/usr/bin/dscacheutil", "-q", "host", "-a", "name", domain).Output()
	if cacheErr != nil {
		fmt.Fprintf(out, "macOS 経由: 解決できませんでした\n")
	} else {
		fmt.Fprintf(out, "macOS 経由:\n%s", string(result))
	}
	ok := len(strings.TrimSpace(string(result))) > 0 && cacheErr == nil
	entries, diskErr := os.ReadDir("/private/etc/resolver")
	if diskErr == nil {
		dataByName := make(map[string][]byte)
		for _, entry := range entries {
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			name := entry.Name()
			data, err := os.ReadFile(filepath.Join("/private/etc/resolver", name))
			if err != nil {
				continue
			}
			dataByName[name] = data
		}
		bestName, bestCfg := selectBestDiskConfig(domain, dataByName)
		if bestName != "" {
			for _, server := range bestCfg.Servers {
				status := directDNSQuery(domain, server, bestCfg.Port)
				fmt.Fprintf(out, "直接問い合わせ %s（%d）: %s\n", server, bestCfg.Port, status)
				if status != "アドレスあり" {
					ok = false
				}
			}
		}
	}
	if !ok {
		fmt.Fprintln(out, "問題あり: macOS 経由で解決できないか、設定が一致していません")
		fmt.Fprintln(out, "macresolver flush を実行し、学内ネットワークに接続してください")
		return 3
	}
	fmt.Fprintln(out, "問題は見つかりませんでした")
	return 0
}

func validResolverName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.Contains(name, "/")
}

func mustReadFile(path string) []byte {
	data, _ := os.ReadFile(path)
	return data
}

func selectBestDiskConfig(host string, entries map[string][]byte) (string, resolverfile.Config) {
	bestName := ""
	bestCfg := resolverfile.Config{}
	bestLabels := -1
	for name, data := range entries {
		if len(data) == 0 {
			continue
		}
		cfg, err := resolverfile.Parse(name, data)
		if err != nil || !domainMatches(host, cfg.EffectiveDomain) {
			continue
		}
		labels := len(strings.Split(cfg.EffectiveDomain, "."))
		if labels > bestLabels {
			bestName = name
			bestCfg = cfg
			bestLabels = labels
		}
	}
	return bestName, bestCfg
}

func domainMatches(host, resolverDomain string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	resolverDomain = strings.TrimSuffix(strings.ToLower(resolverDomain), ".")
	return host == resolverDomain || strings.HasSuffix(host, "."+resolverDomain)
}

func directDNSQuery(host, server string, port int) string {
	query := makeDNSQuery(host)
	address := net.JoinHostPort(server, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("udp", address, 3*time.Second)
	if err != nil {
		return "その他のエラー"
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := conn.Write(query); err != nil {
		return "その他のエラー"
	}
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return "タイムアウト"
		}
		return "その他のエラー"
	}
	if n < 12 {
		return "その他のエラー"
	}
	rcode := binary.BigEndian.Uint16(buf[2:4]) & 0x000f
	if rcode == 3 {
		return "名前なし"
	}
	if rcode != 0 {
		return "その他のエラー"
	}
	answerCount := binary.BigEndian.Uint16(buf[6:8])
	if answerCount == 0 {
		return "名前なし"
	}
	return "アドレスあり"
}

func makeDNSQuery(host string) []byte {
	host = strings.TrimSuffix(host, ".")
	packet := make([]byte, 12)
	binary.BigEndian.PutUint16(packet[0:2], uint16(time.Now().UnixNano()))
	binary.BigEndian.PutUint16(packet[2:4], 0x0100)
	binary.BigEndian.PutUint16(packet[4:6], 1)
	for _, label := range strings.Split(host, ".") {
		packet = append(packet, byte(len(label)))
		packet = append(packet, []byte(label)...)
	}
	packet = append(packet, 0)
	packet = append(packet, 0, 1, 0, 1)
	return packet
}

func normalizeCheckHost(host string) (string, error) {
	host = strings.TrimSpace(strings.ToLower(host))
	host = strings.TrimSuffix(host, ".")
	domain, err := resolverfile.NormalizeDomain(host, false)
	if err != nil {
		return "", fmt.Errorf("ホスト名が正しくありません: %w", err)
	}
	if strings.Count(domain, ".") < 1 {
		return "", fmt.Errorf("ホスト名にドメインを含めてください")
	}
	return domain, nil
}

func runAdd(cmd cli.Command, out, errOut *os.File) int {
	domain, err := resolverfile.NormalizeDomain(cmd.Args[0], cmd.Force)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	if err := resolverfile.ValidateServersAndPort(cmd.Args[1:], cmd.Port); err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	cfg := resolverfile.Config{Name: domain, EffectiveDomain: domain, Servers: cmd.Args[1:], Port: cmd.Port, Managed: true}
	data := resolverfile.Format(cfg)
	target := filepath.Join("/private/etc/resolver", domain)
	existing, readErr := os.ReadFile(target)
	existed := readErr == nil
	if existed && strings.TrimSpace(string(existing)) == strings.TrimSpace(string(data)) {
		fmt.Fprintln(out, "変更はありません")
		return 0
	}
	if !cmd.Yes {
		fmt.Fprintf(out, "次の内容で /etc/resolver/%s を作成します。\n", domain)
		fmt.Print(string(data))
		fmt.Fprintln(out, "注意: この設定は学外のネットワークでも残ります。不要になったら削除してください。")
		fmt.Fprintln(out, "DNS サーバーの IP アドレスが所属組織の案内と一致しているか確認してください。")
		fmt.Fprint(out, "よろしいですか？ [y/N]: ")
		var answer string
		if _, err := fmt.Fscan(os.Stdin, &answer); err != nil || !strings.EqualFold(answer, "y") {
			fmt.Fprintln(out, "確認が取り消されました")
			return 1
		}
	}
	backupRoot, err := backupRoot()
	if err != nil {
		fmt.Fprintln(errOut, "バックアップ保存先を決められませんでした")
		return 1
	}
	if existed {
		if _, err := backup.Save(backupRoot, domain, existing); err != nil {
			fmt.Fprintln(errOut, "バックアップを保存できませんでした。設定は変更していません")
			return 1
		}
	}
	if err := apply.Write(apply.SystemRunner{}, domain, data, existed); err != nil {
		fmt.Fprintln(errOut, "設定の確定中に失敗しました。macresolver list で確認してください")
		return 5
	}
	_ = backup.Cleanup(backupRoot, domain)
	if err := apply.Flush(apply.SystemRunner{}, terminal(os.Stdin)); err != nil {
		fmt.Fprintln(out, "設定は変更しました。キャッシュ消去に失敗しました")
		fmt.Fprintln(out, "macresolver flush を再実行してください")
		return 4
	}
	fmt.Fprintln(out, "設定を追加・変更しました")
	return 0
}

func runRemove(cmd cli.Command, out, errOut *os.File) int {
	name := cmd.Args[0]
	if !validResolverName(name) {
		fmt.Fprintln(errOut, "設定名が正しくありません")
		return 2
	}
	path := filepath.Join("/private/etc/resolver", name)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		fmt.Fprintln(out, "この設定はありません")
		return 1
	}
	if err != nil {
		fmt.Fprintln(errOut, "設定を読み取れませんでした")
		return 1
	}
	fmt.Print(string(data))
	if !cmd.Yes {
		fmt.Fprint(out, "削除してよろしいですか？ [y/N]: ")
		var answer string
		if _, err := fmt.Fscan(os.Stdin, &answer); err != nil || !strings.EqualFold(answer, "y") {
			return 1
		}
	}
	backupRoot, err := backupRoot()
	if err != nil {
		fmt.Fprintln(errOut, "バックアップ保存先を決められませんでした")
		return 1
	}
	if _, err := backup.Save(backupRoot, name, data); err != nil {
		fmt.Fprintln(errOut, "バックアップを保存できませんでした。設定は変更していません")
		return 1
	}
	if err := apply.Remove(apply.SystemRunner{}, name); err != nil {
		fmt.Fprintln(errOut, "削除に失敗しました。設定は変更していません")
		return 1
	}
	_ = backup.Cleanup(backupRoot, name)
	if err := apply.Flush(apply.SystemRunner{}, terminal(os.Stdin)); err != nil {
		fmt.Fprintln(out, "設定は変更しました。キャッシュ消去に失敗しました")
		return 4
	}
	fmt.Fprintln(out, "設定を削除しました")
	return 0
}

func runRestore(cmd cli.Command, out, errOut *os.File) int {
	name := cmd.Args[0]
	if !validResolverName(name) {
		fmt.Fprintln(errOut, "設定名が正しくありません")
		return 2
	}
	backupRoot, err := backupRoot()
	if err != nil {
		fmt.Fprintln(errOut, "バックアップ保存先を決められませんでした")
		return 1
	}
	dir := filepath.Join(backupRoot, name)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		fmt.Fprintln(out, "復元できるバックアップはありません")
		return 1
	}
	latest := entries[len(entries)-1]
	data, err := os.ReadFile(filepath.Join(dir, latest.Name()))
	if err != nil {
		fmt.Fprintln(errOut, "バックアップを読み取れませんでした")
		return 1
	}
	if err := backup.RestoreText(data); err != nil {
		fmt.Fprintln(errOut, "バックアップが復元できる形式ではありません")
		return 1
	}
	if !cmd.Yes {
		fmt.Fprint(out, "復元してよろしいですか？ [y/N]: ")
		var answer string
		if _, err := fmt.Fscan(os.Stdin, &answer); err != nil || !strings.EqualFold(answer, "y") {
			return 1
		}
	}
	target := filepath.Join("/private/etc/resolver", name)
	_, statErr := os.Stat(target)
	existed := statErr == nil
	if existed {
		current, err := os.ReadFile(target)
		if err != nil {
			fmt.Fprintln(errOut, "現在の設定をバックアップできませんでした")
			return 1
		}
		if _, err := backup.Save(backupRoot, name, current); err != nil {
			fmt.Fprintln(errOut, "現在の設定をバックアップできませんでした")
			return 1
		}
	}
	if err := apply.Write(apply.SystemRunner{}, name, data, existed); err != nil {
		fmt.Fprintln(errOut, "復元に失敗しました")
		return 5
	}
	_ = backup.Cleanup(backupRoot, name)
	if err := apply.Flush(apply.SystemRunner{}, terminal(os.Stdin)); err != nil {
		fmt.Fprintln(out, "設定は復元しました。キャッシュ消去に失敗しました")
		return 4
	}
	fmt.Fprintln(out, "バックアップから復元しました")
	return 0
}

func backupRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "Application Support", "macresolver", "backups"), nil
}
