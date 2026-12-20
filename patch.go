package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const patchChunkSize = 4 * 1024 * 1024 // 4 MiB streaming buffer

// BinaryInfo summarizes the binary type and patch state of a target file.
type BinaryInfo struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	Binary bool   `json:"binary"`
	State  string `json:"state"`
	From   int    `json:"from"`
	To     int    `json:"to"`
	Error  string `json:"error,omitempty"`
}

// IsSupportedBinary checks PE, ELF, and Mach-O (thin/fat) magic bytes.
func IsSupportedBinary(head []byte) bool {
	if len(head) >= 2 && head[0] == 'M' && head[1] == 'Z' {
		return true
	}
	if len(head) >= 4 {
		m := head[:4]
		switch {
		case bytes.Equal(m, []byte{0x7f, 'E', 'L', 'F'}):
			return true
		case bytes.Equal(m, []byte{0xcf, 0xfa, 0xed, 0xfe}),
			bytes.Equal(m, []byte{0xce, 0xfa, 0xed, 0xfe}),
			bytes.Equal(m, []byte{0xfe, 0xed, 0xfa, 0xcf}),
			bytes.Equal(m, []byte{0xfe, 0xed, 0xfa, 0xce}):
			return true
		case bytes.Equal(m, []byte{0xca, 0xfe, 0xba, 0xbe}),
			bytes.Equal(m, []byte{0xbe, 0xba, 0xfe, 0xca}):
			return true
		}
	}
	return false
}

func countWithCarry(data, needle []byte, overlap int, eof bool) (count int, nextCarry int) {
	pos := 0
	for {
		idx := bytes.Index(data[pos:], needle)
		if idx < 0 {
			break
		}
		count++
		pos += idx + len(needle)
	}
	if eof {
		return count, 0
	}
	carryStart := len(data) - overlap
	if pos > carryStart {
		carryStart = pos
	}
	if carryStart < 0 {
		carryStart = 0
	}
	return count, len(data) - carryStart
}

// InspectBinary scans a binary with a 4 MiB streaming buffer and overlap across chunks.
func InspectBinary(path string) BinaryInfo {
	info := BinaryInfo{
		Path:   path,
		Exists: isRegularFile(path),
		State:  "missing",
	}
	if !info.Exists {
		return info
	}

	f, err := os.Open(path)
	if err != nil {
		info.State = "error"
		info.Error = err.Error()
		return info
	}
	defer f.Close()

	head := make([]byte, 8)
	nHead, err := io.ReadFull(f, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		info.State = "error"
		info.Error = err.Error()
		return info
	}
	head = head[:nHead]
	info.Binary = IsSupportedBinary(head)
	if !info.Binary {
		info.State = "not_binary"
		return info
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		info.State = "error"
		info.Error = err.Error()
		return info
	}

	needleFrom := []byte(FieldFrom)
	needleTo := []byte(FieldTo)
	overlap := len(needleFrom) - 1
	if len(needleTo)-1 > overlap {
		overlap = len(needleTo) - 1
	}

	buf := make([]byte, patchChunkSize+overlap)
	bufOffset := 0
	carryFrom := 0
	carryTo := 0
	totalFrom := 0
	totalTo := 0

	for {
		n, readErr := f.Read(buf[bufOffset:])
		if readErr != nil && readErr != io.EOF {
			info.State = "error"
			info.Error = readErr.Error()
			return info
		}
		eof := readErr == io.EOF
		totalLen := bufOffset + n
		if totalLen == 0 && eof {
			break
		}

		fromStart := bufOffset - carryFrom
		if fromStart < 0 {
			fromStart = 0
		}
		cFrom, nextCarryFrom := countWithCarry(buf[fromStart:totalLen], needleFrom, overlap, eof)
		totalFrom += cFrom
		carryFrom = nextCarryFrom

		toStart := bufOffset - carryTo
		if toStart < 0 {
			toStart = 0
		}
		cTo, nextCarryTo := countWithCarry(buf[toStart:totalLen], needleTo, overlap, eof)
		totalTo += cTo
		carryTo = nextCarryTo

		if eof {
			break
		}

		keep := carryFrom
		if carryTo > keep {
			keep = carryTo
		}
		if keep > totalLen {
			keep = totalLen
		}
		copy(buf, buf[totalLen-keep:totalLen])
		bufOffset = keep
	}

	info.From = totalFrom
	info.To = totalTo
	switch {
	case totalFrom > 0 && totalTo == 0:
		info.State = "unpatched"
	case totalTo > 0 && totalFrom == 0:
		info.State = "patched"
	case totalFrom > 0 && totalTo > 0:
		info.State = "mixed"
	default:
		info.State = "unknown"
	}
	return info
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// MacOSRunAdmin runs a shell command on macOS via osascript administrator privileges.
func MacOSRunAdmin(shellCmd string) (bool, string) {
	if runtime.GOOS != "darwin" {
		return false, "osascript not available on this platform"
	}
	osascript, err := exec.LookPath("osascript")
	if err != nil {
		return false, "osascript not found"
	}
	escaped := strings.ReplaceAll(shellCmd, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, osascript, "-e", `do shell script "`+escaped+`" with administrator privileges`)
	out, err := cmd.CombinedOutput()
	msg := strings.TrimSpace(string(out))
	if err != nil {
		if msg == "" {
			msg = err.Error()
		}
		return false, msg
	}
	return true, msg
}

func isWindowsFileLockErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrPermission) {
		return true
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "used by another process") ||
		strings.Contains(low, "access is denied") ||
		strings.Contains(low, "sharing violation") ||
		strings.Contains(low, "permission denied")
}

func streamReplaceFile(src io.Reader, dst io.Writer, oldBytes, newBytes []byte) (int, error) {
	overlap := len(oldBytes) - 1
	buf := make([]byte, patchChunkSize+overlap)
	carryLen := 0
	replaced := 0

	for {
		n, readErr := src.Read(buf[carryLen:])
		if readErr != nil && readErr != io.EOF {
			return 0, readErr
		}
		eof := readErr == io.EOF
		totalLen := carryLen + n
		if totalLen == 0 && eof {
			break
		}
		data := buf[:totalLen]
		pos := 0
		for {
			idx := bytes.Index(data[pos:], oldBytes)
			if idx < 0 {
				break
			}
			m := pos + idx
			if m > pos {
				if _, err := dst.Write(data[pos:m]); err != nil {
					return 0, err
				}
			}
			if _, err := dst.Write(newBytes); err != nil {
				return 0, err
			}
			replaced++
			pos = m + len(oldBytes)
		}

		if eof {
			if pos < len(data) {
				if _, err := dst.Write(data[pos:]); err != nil {
					return 0, err
				}
			}
			break
		}

		carryStart := len(data) - overlap
		if pos > carryStart {
			carryStart = pos
		}
		if carryStart < 0 {
			carryStart = 0
		}
		if carryStart > pos {
			if _, err := dst.Write(data[pos:carryStart]); err != nil {
				return 0, err
			}
		}
		carryLen = copy(buf, data[carryStart:])
	}
	return replaced, nil
}

func atomicReplaceBytes(path string, oldBytes, newBytes []byte) (int, bool, error) {
	if len(oldBytes) != len(newBytes) {
		return 0, false, fmt.Errorf("replacement length mismatch: %d != %d", len(oldBytes), len(newBytes))
	}
	fi, err := os.Stat(path)
	if err != nil {
		return 0, false, err
	}
	origMode := fi.Mode()

	src, err := os.Open(path)
	if err != nil {
		if runtime.GOOS != "darwin" && isWindowsFileLockErr(err) {
			return 0, true, fmt.Errorf("file is busy or locked; close Antigravity / agy and retry: %s", path)
		}
		return 0, false, err
	}

	dir := filepath.Dir(path)
	base := filepath.Base(path)
	useTempDir := false
	tmp, err := os.CreateTemp(dir, base+".*.agy-tmp")
	if err != nil {
		if errors.Is(err, os.ErrPermission) || (runtime.GOOS == "windows" && isWindowsFileLockErr(err)) {
			if runtime.GOOS != "darwin" {
				_ = src.Close()
				return 0, true, fmt.Errorf("file is busy or locked; close Antigravity / agy and retry: %s", path)
			}
			useTempDir = true
			tmp, err = os.CreateTemp(os.TempDir(), base+".*.agy-tmp")
		}
		if err != nil {
			_ = src.Close()
			return 0, false, err
		}
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	replaced, err := streamReplaceFile(src, tmp, oldBytes, newBytes)
	_ = src.Close()
	if err != nil {
		_ = tmp.Close()
		return 0, false, err
	}

	mode := origMode
	if runtime.GOOS == "darwin" {
		mode |= 0o200
	}
	_ = tmp.Chmod(mode)

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return 0, false, err
	}
	if err := tmp.Close(); err != nil {
		return 0, false, err
	}

	if replaced == 0 {
		return 0, false, nil
	}

	if !useTempDir {
		err := os.Rename(tmpPath, path)
		if err == nil {
			cleanupTmp = false
			return replaced, false, nil
		}
		if runtime.GOOS != "darwin" {
			if isWindowsFileLockErr(err) {
				return 0, true, fmt.Errorf("file is busy or locked; close Antigravity / agy and retry: %s (%v)", path, err)
			}
			return 0, false, err
		}
	}

	// macOS fallback: elevate privileges via osascript to replace protected bundle files.
	// Probe write access in the parent directory FIRST so TCC App Management never leaves the target deleted.
	qPath := shellQuote(path)
	qDir := shellQuote(filepath.Dir(path))
	qTmp := shellQuote(tmpPath)
	adminCmd := fmt.Sprintf(
		"PROBE=%s/.agy-write-test-$$; "+
			"if ! (touch \"$PROBE\" && rm -f \"$PROBE\") 2>/dev/null; then "+
			"echo 'TCC_APP_MANAGEMENT_DENIED: enable AgyUnlock in System Settings -> Privacy & Security -> App Management'; exit 13; "+
			"fi; "+
			"chflags nouchg %s %s 2>/dev/null || true; "+
			"chmod u+w %s %s 2>/dev/null || true; "+
			"STAGE=%s/.agy-stage-$$; "+
			"{ cp -p %s \"$STAGE\" && mv -f \"$STAGE\" %s && rm -f %s; RC=$?; rm -f \"$STAGE\"; exit $RC; }",
		qDir,
		qPath, qDir,
		qPath, qDir,
		qDir,
		qTmp, qPath, qTmp,
	)
	ok, msg := MacOSRunAdmin(adminCmd)
	if ok {
		cleanupTmp = false
		return replaced, false, nil
	}
	if msg == "" {
		msg = fmt.Sprintf("file is busy or locked; close Antigravity / agy and retry: %s", path)
	}
	return 0, true, errors.New(msg)
}

func enclosingAppBundle(path string) string {
	dir := filepath.Dir(path)
	for {
		if strings.HasSuffix(dir, ".app") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func clearMacOSQuarantineBundle(path string) {
	if runtime.GOOS != "darwin" {
		return
	}
	bundle := enclosingAppBundle(path)
	if bundle == "" {
		return
	}
	xattr, err := exec.LookPath("xattr")
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, xattr, "-dr", "com.apple.quarantine", bundle).Run()
}

func ensureMacOSSignature(path string) (string, error) {
	if runtime.GOOS != "darwin" {
		return "", nil
	}
	clearMacOSQuarantineBundle(path)
	codesign, err := exec.LookPath("codesign")
	if err != nil {
		return "codesign_missing", nil
	}

	vCtx, vCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer vCancel()
	if err := exec.CommandContext(vCtx, codesign, "--verify", "--quiet", path).Run(); err == nil {
		return "", nil
	}

	if fi, err := os.Stat(path); err == nil {
		_ = os.Chmod(path, fi.Mode()|0o200)
	}

	sCtx, sCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer sCancel()
	out, err := exec.CommandContext(sCtx, codesign, "--force", "--sign", "-", path).CombinedOutput()
	if err == nil {
		return "codesign_ok", nil
	}

	errAll := strings.TrimSpace(string(out))
	low := strings.ToLower(errAll)
	if strings.Contains(low, "write permissions") ||
		strings.Contains(low, "permission denied") ||
		strings.Contains(low, "operation not permitted") {
		qPath := shellQuote(path)
		qDir := shellQuote(filepath.Dir(path))
		qCodesign := shellQuote(codesign)
		// Probe write access FIRST (never unlink/overwrite inside a TCC-blocked .app bundle),
		// then sign a writable copy in /tmp and swap atomically via same-dir rename.
		adminCmd := fmt.Sprintf(
			"PROBE=%s/.agy-write-test-$$; "+
				"if ! (touch \"$PROBE\" && rm -f \"$PROBE\") 2>/dev/null; then "+
				"echo 'TCC_APP_MANAGEMENT_DENIED: enable AgyUnlock in System Settings -> Privacy & Security -> App Management'; exit 13; "+
				"fi; "+
				"chflags nouchg %s %s 2>/dev/null || true; "+
				"chmod u+w %s %s 2>/dev/null || true; "+
				"xattr -d com.apple.quarantine %s 2>/dev/null || true; "+
				"TMP=$(mktemp /tmp/agy-sign.XXXXXX) && "+
				"STAGE=%s/.agy-sign-stage-$$ && "+
				"{ cp -p %s \"$TMP\" && chmod u+w \"$TMP\" && (xattr -cr \"$TMP\" 2>/dev/null || true) && "+
				"%s --force --sign - \"$TMP\" && cp -p \"$TMP\" \"$STAGE\" && mv -f \"$STAGE\" %s; "+
				"RC=$?; rm -f \"$TMP\" \"$STAGE\"; exit $RC; }",
			qDir,
			qPath, qDir,
			qPath, qDir,
			qPath,
			qDir,
			qPath,
			qCodesign, qPath,
		)
		ok, adminErr := MacOSRunAdmin(adminCmd)
		if ok {
			return "codesign_ok", nil
		}
		if adminErr != "" {
			errAll = adminErr
		}
	}
	if errAll == "" {
		errAll = err.Error()
	}
	return "codesign_fail", errors.New(errAll)
}

// PatchTarget applies or reverts the ineligible <-> inexigible patch atomically.
func PatchTarget(t Target, undo bool) (changed bool, noteCode string, count int, err error) {
	targetPath := t.Resolved
	if targetPath == "" {
		targetPath = t.Path
	}

	info := InspectBinary(targetPath)
	switch info.State {
	case "missing":
		return false, "patch_missing", 0, nil
	case "not_binary":
		return false, "patch_not_binary", 0, nil
	case "mixed":
		return false, "patch_mixed", 0, nil
	case "unknown":
		return false, "patch_unknown", 0, nil
	case "error":
		return false, "patch_read_err", 0, errors.New(info.Error)
	}

	var oldBytes, newBytes []byte
	var doneCode string
	if !undo {
		if info.State == "patched" {
			if signCode, signErr := ensureMacOSSignature(targetPath); signErr != nil {
				return false, signCode, 0, signErr
			}
			return false, "patch_already", 0, nil
		}
		oldBytes, newBytes = []byte(FieldFrom), []byte(FieldTo)
		doneCode = "patch_done"
	} else {
		if info.State == "unpatched" {
			return false, "patch_clean", 0, nil
		}
		oldBytes, newBytes = []byte(FieldTo), []byte(FieldFrom)
		doneCode = "patch_undone"
	}

	n, busy, err := atomicReplaceBytes(targetPath, oldBytes, newBytes)
	if err != nil {
		if busy {
			return false, "patch_busy", 0, err
		}
		return false, "patch_write_err", 0, err
	}
	if n == 0 {
		return false, "patch_nothing", 0, nil
	}

	if signCode, signErr := ensureMacOSSignature(targetPath); signErr != nil {
		return true, signCode, n, signErr
	}
	return true, doneCode, n, nil
}
