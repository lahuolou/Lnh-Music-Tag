package taglibx

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCopyFileAppliesSourceMode 回归：copyFile 必须把源文件权限位应用到 dst。
// os.OpenFile 的 perm 参数对已存在的 dst 无效，复制后必须显式 chmod。
func TestCopyFileAppliesSourceMode(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.bin")
	if err := os.WriteFile(src, []byte("payload"), 0o644); err != nil {
		t.Fatalf("write src: %v", err)
	}
	for _, mode := range []os.FileMode{0o640, 0o664, 0o600, 0o700} {
		if err := os.Chmod(src, mode); err != nil {
			t.Fatalf("chmod src %v: %v", mode, err)
		}
		dst, err := os.CreateTemp(dir, ".copy-*")
		if err != nil {
			t.Fatalf("create dst: %v", err)
		}
		dstName := dst.Name()
		_ = dst.Close()
		if err := copyFile(src, dstName); err != nil {
			t.Fatalf("copyFile mode %o: %v", mode, err)
		}
		fi, err := os.Stat(dstName)
		if err != nil {
			t.Fatalf("stat dst: %v", err)
		}
		if got := fi.Mode().Perm(); got != mode {
			t.Errorf("copyFile 未保留权限位: 源 %o, 目标 %o", mode, got)
		}
		body, err := os.ReadFile(dstName)
		if err != nil {
			t.Fatalf("read dst: %v", err)
		}
		if string(body) != "payload" {
			t.Errorf("复制内容不一致: %q", body)
		}
	}
}

// TestSaveTagsAtomicPreservesMode 回归：原子写标签后，成品的权限位与写前一致。
// 修复前 makeTempCopy 的临时文件恒 0600，rename 覆盖后用户文件的 0640/0664 被改掉。
func TestSaveTagsAtomicPreservesMode(t *testing.T) {
	dir := t.TempDir()
	for _, mode := range []os.FileMode{0o600, 0o640, 0o664} {
		f := filepath.Join(dir, "keeper-"+mode.String()+".m4a")
		makeAudio(t, f)
		if err := os.Chmod(f, mode); err != nil {
			t.Fatalf("chmod %v: %v", mode, err)
		}
		if err := SaveTagsAtomic(f, map[string][]string{Title: {"权限位"}}, false); err != nil {
			t.Fatalf("SaveTagsAtomic mode %o: %v", mode, err)
		}
		fi, err := os.Stat(f)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		if got := fi.Mode().Perm(); got != mode {
			t.Errorf("原子写改了权限位: 写前 %o, 写后 %o", mode, got)
		}
	}
}

// TestSaveCoverAtomicPreservesMode 回归：封面写入走同一路径，同样不能改权限位。
func TestSaveCoverAtomicPreservesMode(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "cover-mode.m4a")
	makeAudio(t, f)
	if err := os.Chmod(f, 0o640); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	img := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46}
	if err := SaveCoverAtomic(f, img); err != nil {
		t.Fatalf("SaveCoverAtomic: %v", err)
	}
	fi, err := os.Stat(f)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := fi.Mode().Perm(); got != 0o640 {
		t.Errorf("封面写入改了权限位: 0o640 -> %o", got)
	}
}
