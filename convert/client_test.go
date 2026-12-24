package convert

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func init() {
	// 检查 mediainfo 命令是否可用
	// mediainfo用于获取媒体文件的详细信息
	if _, err := exec.LookPath("mediainfo"); err != nil {
		log.Fatal("未找到 mediainfo 命令，请先安装 mediainfo")
	}

	// 检查 ffmpeg 命令是否可用
	// ffmpeg用于音视频文件的处理（合并、转码等）
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		log.Fatal("未找到 ffmpeg 命令，请先安装 ffmpeg")
	}
	log.Println("系统环境检查通过: mediainfo 和 ffmpeg 命令可用")
}

func TestIsFFmpegOutputExistsError(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want bool
	}{
		{
			name: "already exists",
			out:  "File 'done/video.mp4' already exists. Overwrite? [y/N] Not overwriting - exiting",
			want: true,
		},
		{
			name: "error opening output file exists",
			out:  "Error opening output file done/video.mp4.\nError opening output files: File exists",
			want: true,
		},
		{
			name: "other ffmpeg error",
			out:  "Error opening output file done/video.mp4.\nInvalid argument",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isFFmpegOutputExistsError([]byte(tt.out)); got != tt.want {
				t.Fatalf("isFFmpegOutputExistsError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRunFFmpegWithUniqueOutput(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "video.mp4")
	original := []byte("existing output")
	if err := os.WriteFile(output, original, 0644); err != nil {
		t.Fatal(err)
	}

	args := []string{"-f", "lavfi", "-i", "color=c=black:s=64x64:d=0.1", "-c:v", "mpeg4"}
	actualOutput, ffmpegOut, err := runFFmpegWithUniqueOutput(args, output)
	if err != nil {
		t.Fatalf("runFFmpegWithUniqueOutput() error = %v, output:\n%s", err, ffmpegOut)
	}
	if actualOutput == output {
		t.Fatalf("expected a random output path, got original path %s", output)
	}
	if filepath.Dir(actualOutput) != dir || filepath.Ext(actualOutput) != ".mp4" {
		t.Fatalf("unexpected retry output path: %s", actualOutput)
	}
	gotOriginal, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotOriginal) != string(original) {
		t.Fatalf("original output was overwritten: %q", gotOriginal)
	}
	if _, err := os.Stat(actualOutput); err != nil {
		t.Fatalf("retry output was not created: %v", err)
	}
}

// go test -v -timeout 10h -run TestConvert
func TestConvert(t *testing.T) {
	src := "D:\\Users\\Public\\Videos\\bilibili"
	dst := "D:\\Users\\Public\\Videos\\DONE"
	Convert(src, dst)
}
