package convert

import (
	"AVmerger/replace"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/zhangyiming748/FastMediaInfo"
)

type VideoInfo struct {
	Type           string      `json:"type"`
	Codecid        json.Number `json:"codecid"`
	GroupId        interface{} `json:"groupId"`
	ItemId         json.Number `json:"itemId"`
	Aid            json.Number `json:"aid"`
	Cid            json.Number `json:"cid"`
	Bvid           string      `json:"bvid"`
	P              json.Number `json:"p"`
	TabP           json.Number `json:"tabP"`
	TabName        string      `json:"tabName"`
	Uid            json.Number `json:"uid"`
	Uname          string      `json:"uname"`
	Avatar         string      `json:"avatar"`
	CoverUrl       string      `json:"coverUrl"`
	Title          string      `json:"title"`
	Duration       json.Number `json:"duration"`
	GroupTitle     string      `json:"groupTitle"`
	GroupCoverUrl  string      `json:"groupCoverUrl"`
	Danmaku        json.Number `json:"danmaku"`
	View           json.Number `json:"view"`
	Pubdate        json.Number `json:"pubdate"`
	Vt             json.Number `json:"vt"`
	IsCheese       bool        `json:"isCheese"`
	Status         string      `json:"status"`
	Active         bool        `json:"active"`
	Loaded         bool        `json:"loaded"`
	Qn             json.Number `json:"qn"`
	AllowHEVC      bool        `json:"allowHEVC"`
	CreateTime     json.Number `json:"createTime"`
	CoverPath      string      `json:"coverPath"`
	GroupCoverPath string      `json:"groupCoverPath"`
	UpdateTime     json.Number `json:"updateTime"`
	TotalSize      json.Number `json:"totalSize"`
	LoadedSize     json.Number `json:"loadedSize"`
	Progress       json.Number `json:"progress"`
	Speed          json.Number `json:"speed"`
	CompletionTime json.Number `json:"completionTime"`
	ReportedSize   json.Number `json:"reportedSize"`
}

const maxOutputRetries = 3

// isFFmpegOutputExistsError 判断 ffmpeg 是否因为输出文件已存在而拒绝写入。
func isFFmpegOutputExistsError(out []byte) bool {
	message := strings.ToLower(string(out))
	if strings.Contains(message, "already exists") || strings.Contains(message, "not overwriting") {
		return true
	}
	return strings.Contains(message, "error opening output") && strings.Contains(message, "file exists")
}

// randomAvailableOutputPath 在原文件名的扩展名前追加随机数，并尽量避免再次碰到已有文件。
func randomAvailableOutputPath(outputPath string) (string, error) {
	ext := filepath.Ext(outputPath)
	base := strings.TrimSuffix(outputPath, ext)
	for i := 0; i < 10; i++ {
		candidate := fmt.Sprintf("%s_%06d%s", base, rand.IntN(1_000_000), ext)
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("多次生成随机文件名后仍与已有文件冲突: %s", outputPath)
}

// runFFmpegWithUniqueOutput 执行 ffmpeg，并在输出文件已存在时改用随机文件名重试。
// args 不包含输出路径；函数会显式加入 -n，避免 ffmpeg 交互式询问是否覆盖。
func runFFmpegWithUniqueOutput(args []string, outputPath string) (actualOutput string, out []byte, err error) {
	currentOutput := outputPath
	for attempt := 0; ; attempt++ {
		cmdArgs := make([]string, 0, len(args)+2)
		cmdArgs = append(cmdArgs, args...)
		cmdArgs = append(cmdArgs, "-n", currentOutput)
		cmd := exec.Command("ffmpeg", cmdArgs...)
		log.Printf("执行 ffmpeg (第 %d 次尝试): %s", attempt+1, cmd.String())
		out, err = cmd.CombinedOutput()
		if err == nil {
			return currentOutput, out, nil
		}
		if !isFFmpegOutputExistsError(out) || attempt == maxOutputRetries {
			return currentOutput, out, err
		}
		nextOutput, pathErr := randomAvailableOutputPath(outputPath)
		if pathErr != nil {
			return currentOutput, out, errors.Join(err, pathErr)
		}
		log.Printf("⚠️ 输出文件已存在，下次尝试改用随机文件名: %s", nextOutput)
		currentOutput = nextOutput
	}
}

func Convert(root, dst string) (err error) {
	var failures []error
	files, err := FindVideoInfoFiles(root)
	if len(files) == 0 {
		log.Fatalf("未找到%s目录下的任何videoInfo.json文件\n", root)
	}
	if err != nil {
		return err
	} else {
		log.Printf("files is %+v\n", files)
	}
	for _, file := range files {
		log.Printf("json file is %s\n", file)
		dir := filepath.Dir(file)
		log.Printf("dir is %s\n", dir)
		media, err := FindM4sFiles(dir)
		if err != nil {
			log.Printf("❌ 查找 m4s 文件失败 [目录: %s]: %v", dir, err)
			failures = append(failures, err)
			continue
		}
		if len(media) != 2 {
			if len(media) > 2 {
				log.Printf("m4s文件多于两个,判断真正需要的两个文件\n")
				// 显式分离纯音频文件和 HEVC/AVC 视频文件, 避免多个视频质量文件残留
				var audioFiles, videoFiles []string
				for _, f := range media {
					RemoveEncryptionHeader(f)
					mi := FastMediaInfo.GetStandMediaInfo(f)
					log.Printf("m4s真实的媒体文件信息为%+v\n", mi)
					if mi.Audio.Format != "" && mi.Video.Format == "" {
						audioFiles = append(audioFiles, f)
					} else if mi.Video.Format == "HEVC" || mi.Video.Format == "AVC" {
						videoFiles = append(videoFiles, f)
					} else {
						log.Printf("跳过非纯音频且非 HEVC/AVC 格式的文件: %s", f)
					}
				}
				media = media[:0]
				if len(audioFiles) > 0 {
					media = append(media, audioFiles[0])
				}
				if len(videoFiles) > 0 {
					media = append(media, videoFiles[0])
				}
				if len(media) != 2 {
					log.Printf("未能正确分离音视频文件(audio=%d, video=%d), 跳过\n", len(audioFiles), len(videoFiles))
					continue
				}
			} else {
				log.Printf("m4s文件少于两个,跳过\n")
				continue
			}
		}
		log.Printf("media file is %s\n", media)
		if err = RemoveEncryptionHeader(media[0]); err != nil {
			log.Printf("❌ 清理文件头失败 [文件: %s]: %v", media[0], err)
			failures = append(failures, err)
			continue
		}
		if err = RemoveEncryptionHeader(media[1]); err != nil {
			log.Printf("❌ 清理文件头失败 [文件: %s]: %v", media[1], err)
			failures = append(failures, err)
			continue
		}
		vi, infoErr := ReadVideoInfo(file)
		if infoErr != nil {
			log.Printf("❌ 读取视频信息失败: %v", infoErr)
			failures = append(failures, infoErr)
			continue
		}
		log.Printf("videoInfo = %+v\n", vi)
		bid := vi.Bvid
		log.Printf("bid = %s\n", bid)
		// 清理标题中的非法字符
		cleanTitle := replace.ForFileName(vi.Title)
		baseDir := filepath.Join(dst, vi.Uname)
		os.MkdirAll(baseDir, 0755)
		title := strings.Join([]string{cleanTitle, "mp4"}, ".")
		target := filepath.Join(baseDir, title)
		log.Printf("原始标题: %s\n清理后标题: %s\n输出文件: %s\n", vi.Title, cleanTitle, target)
		mi1 := FastMediaInfo.GetStandMediaInfo(media[0])
		mi2 := FastMediaInfo.GetStandMediaInfo(media[1])
		args := []string{"-i", media[0], "-i", media[1], "-c:v", "copy", "-c:a", "copy"}
		// args = append(args, "-vf", "minterpolate=fps=60:mi_mode=mci:mc_mode=aobmc:me_mode=bidir:vsbmc=1")
		if mi1.Video.Format == "HEVC" || mi2.Video.Format == "HEVC" {
			log.Printf("视频格式为hevc,添加hvc1")
			args = append(args, "-tag:v", "hvc1")
		}
		{
			// 使用引号包裹元数据值，避免特殊字符问题
			title := fmt.Sprintf("title=%s", vi.Title)
			args = append(args, "-metadata", title)

			artist := fmt.Sprintf("artist=%s", vi.Uname)
			args = append(args, "-metadata", artist)

			// 将字符串时间戳转换为 int64
			var timeStamp int64
			if ts, err := strconv.ParseInt(vi.CompletionTime.String(), 10, 64); err == nil {
				timeStamp = ts
			}
			t := time.Unix(timeStamp/1000, 0)
			formattedTime := t.Format("2006-01-02 15:04:05")
			comment := fmt.Sprintf("comment=%s", formattedTime)
			args = append(args, "-metadata", comment)
		}
		log.Printf("开始转换:\n  输入文件1: %s\n  输入文件2: %s\n  初始输出文件: %s\n", media[0], media[1], target)
		actualTarget, out, convertErr := runFFmpegWithUniqueOutput(args, target)
		if convertErr != nil {
			log.Printf("❌ ffmpeg命令执行失败:\n  错误码: %v\n  错误类型: %T\n  完整输出:\n%s\n", convertErr, convertErr, string(out))
			failures = append(failures, fmt.Errorf("ffmpeg转换失败 [文件: %s -> %s]: %w", media[0], actualTarget, convertErr))
			continue
		}
		target = actualTarget
		log.Printf("✅ 转换成功,输出文件: %s\nffmpeg输出:\n%s", target, string(out))
		if audio, err := GetMusicFile(media[0], media[1]); err != nil {
			log.Printf("音频转换失败%v\n", err)
		} else {
			opus := strings.Replace(target, ".mp4", ".opus", 1)
			args := []string{"-i", audio}
			args = append(args, "-c:a", "libopus")
			args = append(args, "-map_metadata", "-1")
			args = append(args, "-b:a", "160k")
			args = append(args, "-application", "audio")
			{
				// 使用清理后的标题
				title := fmt.Sprintf("title=%s", cleanTitle)
				args = append(args, "-metadata", title)

				artist := fmt.Sprintf("artist=%s", vi.Uname)
				args = append(args, "-metadata", artist)

				// 将字符串时间戳转换为 int64
				var timeStamp int64
				if ts, err := strconv.ParseInt(vi.CompletionTime.String(), 10, 64); err == nil {
					timeStamp = ts
				}
				t := time.Unix(timeStamp/1000, 0)
				formattedTime := t.Format("2006-01-02 15:04:05")
				comment := fmt.Sprintf("comment=%s", formattedTime)
				args = append(args, "-metadata", comment)
			}
			log.Printf("开始音频转换:\n  输入: %s\n  初始输出: %s\n", audio, opus)
			actualOpus, audioOut, audioErr := runFFmpegWithUniqueOutput(args, opus)
			if audioErr != nil {
				log.Printf("❌ Opus转换失败:\n  错误: %v\n  输出:\n%s\n", audioErr, string(audioOut))
				failures = append(failures, fmt.Errorf("Opus转换失败 [文件: %s -> %s]: %w", audio, actualOpus, audioErr))
				continue
			}
			log.Printf("✅ Opus转换成功,输出文件: %s", actualOpus)
		}
		log.Printf("转换成功,删除源文件\n")
		os.Remove(media[0])
		os.Remove(media[1])
		os.Remove(file)
	}
	if len(failures) > 0 {
		return fmt.Errorf("共有 %d 个条目处理失败: %w", len(failures), errors.Join(failures...))
	}
	return nil
}

func FindVideoInfoFiles(rootDir string) ([]string, error) {
	var results []string

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// 跳过以"."开头的隐藏文件或目录（如 macOS 作为外部存储挂载时产生的挂载点）
		if path != rootDir && strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !info.IsDir() && info.Name() == "videoInfo.json" {
			absPath, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			results = append(results, absPath)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return results, nil
}

func FindM4sFiles(rootDir string) ([]string, error) {
	var results []string

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// 跳过以"."开头的隐藏文件或目录（如 macOS 作为外部存储挂载时产生的挂载点）
		if path != rootDir && strings.HasPrefix(info.Name(), ".") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !info.IsDir() && filepath.Ext(path) == ".m4s" {
			absPath, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			results = append(results, absPath)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return results, nil
}

func ReadVideoInfo(jsonPath string) (*VideoInfo, error) {
	// 打开 JSON 文件
	file, err := os.Open(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("无法打开文件 %s: %w", jsonPath, err)
	}
	defer file.Close()

	// 读取文件内容
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件 %s: %w", jsonPath, err)
	}

	// 解析 JSON 到 VideoInfo 结构体
	var videoInfo VideoInfo
	if err := json.Unmarshal(content, &videoInfo); err != nil {
		return nil, fmt.Errorf("无法解析 JSON 文件 %s: %w", jsonPath, err)
	}

	return &videoInfo, nil
}

func RemoveEncryptionHeader(filePath string) error {
	// 打开加密的视频文件
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// 读取文件内容
	content, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	// 查找第一个非"30"的位置，并计数
	var cleanContent []byte
	count := 0
	for i := 0; i < len(content); {
		if content[i] == 0x30 {
			count++
			i++
			continue
		}
		cleanContent = content[i:]
		break
	}

	// 打印删除的数量
	log.Printf("成功删除 %d 个'30'字符\n", count)

	// 写回文件
	return os.WriteFile(filePath, cleanContent, 0644)
}

// probeAV 用 ffprobe 探测一个媒体文件里包含哪些流
// 返回: hasAudio(是否含音频流), hasVideo(是否含视频流), err(ffprobe 探测是否出错)
func probeAV(path string) (hasAudio, hasVideo bool, err error) {
	// ffprobe -v error -show_entries stream=codec_type -of csv=p=0 <file>
	// 每行输出一个流类型, 如 video / audio
	out, err := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "stream=codec_type",
		"-of", "csv=p=0",
		path,
	).Output()
	if err != nil {
		return false, false, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		switch strings.TrimSpace(line) {
		case "audio":
			hasAudio = true
		case "video":
			hasVideo = true
		}
	}
	return hasAudio, hasVideo, nil
}

// GetMusicFile 从两个 m4s 文件中选出真正的音频文件
// 优先用 FastMediaInfo(基于 mediainfo, 已在 init 中检查可用性) 判断流类型,
// 其次用 ffprobe, 最后兜底按文件大小选较小的。
// 不再单纯依赖文件大小: 低分辨率/高效率编码(如 AV1)的视频流可能比音频流还小,
// 按大小会误选到纯视频文件, 导致音频转换报 "Output file does not contain any stream"
func GetMusicFile(file1, file2 string) (string, error) {
	// 优先用 FastMediaInfo (mediainfo) 判断流类型, 不依赖可能未安装的 ffprobe
	mi1 := FastMediaInfo.GetStandMediaInfo(file1)
	mi2 := FastMediaInfo.GetStandMediaInfo(file2)
	a1, v1 := mi1.Audio.Format != "", mi1.Video.Format != ""
	a2, v2 := mi2.Audio.Format != "", mi2.Video.Format != ""
	if a1 || v1 || a2 || v2 {
		// 至少一个文件被成功识别, 用识别结果判断
		pure1, pure2 := a1 && !v1, a2 && !v2
		if pure1 != pure2 {
			if pure1 {
				return file1, nil
			}
			return file2, nil
		}
		if a1 != a2 {
			if a1 {
				return file1, nil
			}
			return file2, nil
		}
	}

	// FastMediaInfo 无法区分时, 尝试 ffprobe
	a1p, v1p, err1 := probeAV(file1)
	a2p, v2p, err2 := probeAV(file2)
	if err1 == nil && err2 == nil {
		pure1p, pure2p := a1p && !v1p, a2p && !v2p
		if pure1p != pure2p {
			if pure1p {
				return file1, nil
			}
			return file2, nil
		}
		if a1p != a2p {
			if a1p {
				return file1, nil
			}
			return file2, nil
		}
	} else {
		log.Printf("⚠️ ffprobe 探测流类型失败(%v / %v)", err1, err2)
	}
	// 兜底: 无法通过流类型区分时(如两个都含音视频或探测失败), 按文件大小选较小的
	stat1, err := os.Stat(file1)
	if err != nil {
		return "", err
	}

	stat2, err := os.Stat(file2)
	if err != nil {
		return "", err
	}

	if stat1.Size() <= stat2.Size() {
		return file1, nil
	}
	return file2, nil
}
