package taglibx

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestSaveTagsAtomicSkipsUnchanged 验证「无变化的写入不落盘」：第二次写同样的值
// 必须保留 inode 与 mtime（外部同步工具据此判断文件是否被改动）。
func TestSaveTagsAtomicSkipsUnchanged(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "nochange.m4a")
	makeAudio(t, f)

	tags := map[string][]string{Title: {"不变"}, Artist: {"歌手"}}
	if err := SaveTagsAtomic(f, tags, false); err != nil {
		t.Fatalf("first save: %v", err)
	}
	before, err := os.Stat(f)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}

	if err := SaveTagsAtomic(f, tags, false); err != nil {
		t.Fatalf("second save: %v", err)
	}
	after, err := os.Stat(f)
	if err != nil {
		t.Fatalf("stat after: %v", err)
	}
	if !os.SameFile(before, after) {
		t.Errorf("无变化的写入重写了文件（inode 已变）")
	}
	if !before.ModTime().Equal(after.ModTime()) {
		t.Errorf("无变化的写入刷新了 mtime: %v -> %v", before.ModTime(), after.ModTime())
	}

	// 值真的变了就必须重写
	if err := SaveTagsAtomic(f, map[string][]string{Title: {"已改"}}, false); err != nil {
		t.Fatalf("changed save: %v", err)
	}
	tr, err := ReadTrack(f)
	if err != nil {
		t.Fatalf("reread: %v", err)
	}
	if tr.Tags[Title] != "已改" {
		t.Errorf("标题未更新: %q", tr.Tags[Title])
	}
}

// TestSaveCoverAtomicSkipsIdentical 验证重复写同一张封面不落盘。
func TestSaveCoverAtomicSkipsIdentical(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "cover.m4a")
	makeAudio(t, f)

	img := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x00}, 64)...)
	if err := SaveCoverAtomic(f, img); err != nil {
		t.Fatalf("first cover: %v", err)
	}
	before, err := os.Stat(f)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if err := SaveCoverAtomic(f, img); err != nil {
		t.Fatalf("second cover: %v", err)
	}
	after, err := os.Stat(f)
	if err != nil {
		t.Fatalf("stat after: %v", err)
	}
	if !os.SameFile(before, after) {
		t.Errorf("同一张封面重复写入重写了文件")
	}
}
