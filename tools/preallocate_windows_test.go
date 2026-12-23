package tools

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestPreallocateFileReservesSpaceWithoutExtendingEOF(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "media.downloading"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	const size = 1 << 20
	supported, err := preallocateFile(file, size)
	if err != nil {
		t.Fatal(err)
	}
	if !supported {
		t.Skip("测试所在的文件系统不支持预分配")
	}

	var info struct {
		allocationSize int64
		endOfFile      int64
		numberOfLinks  uint32
		deletePending  byte
		directory      byte
		_              [2]byte
	}
	if err := windows.GetFileInformationByHandleEx(windows.Handle(file.Fd()), windows.FileStandardInfo,
		(*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		t.Fatal(err)
	}
	if info.allocationSize < size || info.endOfFile != 0 {
		t.Fatalf("分配大小=%d，逻辑长度=%d；预期至少分配 %d 字节且不改变逻辑长度", info.allocationSize, info.endOfFile, size)
	}
}

func TestTruncatingResumeFileReleasesAllocation(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "media.resume-part"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	const size, prefix = 1 << 20, 4 << 10
	if err := file.Truncate(prefix); err != nil {
		t.Fatal(err)
	}
	if supported, err := reserveDownloadSpace(file, &mediaInfo{Size: size}); err != nil {
		t.Fatal(err)
	} else if !supported {
		t.Skip("测试所在的文件系统不支持预分配")
	}
	if err := trimResumeFile(file, prefix, true); err != nil {
		t.Fatal(err)
	}
	var info struct {
		allocationSize int64
		endOfFile      int64
		numberOfLinks  uint32
		deletePending  byte
		directory      byte
		_              [2]byte
	}
	if err := windows.GetFileInformationByHandleEx(windows.Handle(file.Fd()), windows.FileStandardInfo,
		(*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		t.Fatal(err)
	}
	if info.allocationSize >= size || info.endOfFile != prefix {
		t.Fatalf("截断后分配大小 = %d，逻辑长度 = %d；应释放尾部空间并保留 %d 字节", info.allocationSize, info.endOfFile, prefix)
	}
}
