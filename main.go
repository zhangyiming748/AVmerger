package main

import (
	"context"
	"log"
	"os"
	"strings"

	badgerdb "AVmerger/badgerDB"
	"AVmerger/core"
	"AVmerger/cover"
	"AVmerger/rename"
	"AVmerger/util"

	"github.com/spf13/cobra"
)

var (
	version  = "unknown" // 通过编译时注入版本号
	src      string
	dst      string
	archive  string
	dir      string
	keywords string
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本号",
	Long:  `显示 AVmerger 的版本信息`,
	Run: func(cmd *cobra.Command, args []string) {
		println("AVmerger version", version)
	},
}

var rootCmd = &cobra.Command{
	Use:   "AVmerger",
	Short: "哔哩哔哩缓存视频合并工具",
	Long:  `AVmerger 是一个用于合并哔哩哔哩(Bilibili)手机版缓存视频的命令行工具`,
}

var clientCmd = &cobra.Command{
	Use:   "client",
	Short: "处理 B 站客户端缓存视频",
	Long:  `从 B 站客户端缓存目录中转换并处理视频文件到目标目录`,
	Run: func(cmd *cobra.Command, args []string) {
		if src == dst {
			log.Fatal("src 不能和 dst 相同,程序运行后 src 目录会被删除")
		}
		var kwSlice []string
		if keywords != "" {
			keywords = strings.ReplaceAll(keywords, "；", ";")
			kwSlice = strings.Split(keywords, ";")
		}
		core.Client(src, dst)
		if archive != "" {
			core.ClassifyAfterMerge(dst, archive, kwSlice)
		}
	},
}

var android2pcCmd = &cobra.Command{
	Use:   "a2p",
	Short: "转换安卓客户端下载目录",
	Long:  `将安卓客户端下载目录中的音视频文件合并并转换到 PC 端格式`,
	Run: func(cmd *cobra.Command, args []string) {
		if src == dst {
			log.Fatal("src 不能和 dst 相同，程序运行后 src 目录会被删除")
		}
		var kwSlice []string
		if keywords != "" {
			keywords = strings.ReplaceAll(keywords, "；", ";")
			kwSlice = strings.Split(keywords, ";")
		}
		core.Android2PC(src, dst)
		if archive != "" {
			core.ClassifyAfterMerge(dst, archive, kwSlice)
		}
	},
}

var coverCmd = &cobra.Command{
	Use:   "cover",
	Short: "归档封面图片",
	Long:  `将源目录下的所有 cover.jpg 文件移动到目标目录并按顺序重命名`,
	Run: func(cmd *cobra.Command, args []string) {

		if src == dst {
			log.Fatal("src 不能和 dst 相同")
		}
		cover.ArchiveCovers(src, dst)
	},
}

var archiveCmd = &cobra.Command{
	Use:   "archive",
	Short: "归档合并后的视频文件",
	Long:  `将源目录中合并后的视频文件按照分类规则归档到目标目录`,
	Run: func(cmd *cobra.Command, args []string) {
		if src == dst {
			log.Fatal("src 不能和 dst 相同")
		}
		var kwSlice []string
		if keywords != "" {
			keywords = strings.ReplaceAll(keywords, "；", ";")
			kwSlice = strings.Split(keywords, ";")
		}
		core.ClassifyAfterMerge(src, dst, kwSlice)
	},
}

var renameCmd = &cobra.Command{
	Use:   "rename",
	Short: "批量重命名文件",
	Long:  `批量替换指定目录下所有文件名中的特定字符串`,
	Run: func(cmd *cobra.Command, args []string) {
		rename.RenameAll(dir, src, dst)
	},
}

func init() {
	util.SetLog("avmerge.log")
	home, _ := os.UserHomeDir()
	badgerdb.InitDB(home)

	// 为根命令添加版本标志
	rootCmd.Flags().BoolP("version", "v", false, "显示版本号")

	// 处理根命令的版本标志
	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if versionFlag, _ := cmd.Flags().GetBool("version"); versionFlag {
			println("AVmerger version", version)
			return nil
		}
		// 如果没有子命令,显示帮助
		if len(args) == 0 {
			return cmd.Help()
		}
		return nil
	}

	// 为 client 命令添加标志
	clientCmd.Flags().StringVarP(&src, "src", "i", "", "B 站客户端缓存目录基础路径 (可选，为空则使用默认路径)")
	clientCmd.Flags().StringVarP(&dst, "dst", "o", "", "输出目录基础路径 (必填)")
	clientCmd.Flags().StringVarP(&archive, "archive", "a", "", "归档目录基础路径 (可选，用于分类整理合并后的文件)")
	clientCmd.Flags().StringVarP(&keywords, "keyword", "k", "", "分类关键词，多个关键词用分号分隔 (可选)")
	clientCmd.MarkFlagRequired("dst")

	// 为 android2pc 命令添加标志
	android2pcCmd.Flags().StringVarP(&src, "src", "i", "", "安卓客户端下载目录路径 (必填)")
	android2pcCmd.Flags().StringVarP(&dst, "dst", "o", "", "输出目录基础路径 (必填)")
	android2pcCmd.Flags().StringVarP(&archive, "archive", "a", "", "归档目录基础路径 (可选，用于分类整理合并后的文件)")
	android2pcCmd.Flags().StringVarP(&keywords, "keyword", "k", "", "分类关键词，多个关键词用分号分隔 (可选)")
	android2pcCmd.MarkFlagRequired("src")
	android2pcCmd.MarkFlagRequired("dst")

	// 为 cover 命令添加标志
	coverCmd.Flags().StringVarP(&src, "src", "i", "", "源目录路径 (必填)")
	coverCmd.Flags().StringVarP(&dst, "dst", "o", "", "目标目录路径 (必填)")
	coverCmd.MarkFlagRequired("src")
	coverCmd.MarkFlagRequired("dst")

	// 为 archive 命令添加标志
	archiveCmd.Flags().StringVarP(&src, "src", "i", "", "源目录路径 (必填)")
	archiveCmd.Flags().StringVarP(&dst, "dst", "o", "", "目标目录路径 (必填)")
	archiveCmd.Flags().StringVarP(&keywords, "keyword", "k", "", "分类关键词，多个关键词用分号分隔 (可选)")
	archiveCmd.MarkFlagRequired("src")
	archiveCmd.MarkFlagRequired("dst")

	// 为 rename 命令添加标志
	renameCmd.Flags().StringVarP(&dir, "dir", "d", "", "要处理的根目录路径 (必填)")
	renameCmd.Flags().StringVarP(&src, "src", "i", "", "需要被替换的字符串 (必填)")
	renameCmd.Flags().StringVarP(&dst, "dst", "o", "", "替换后的字符串 (必填)")
	renameCmd.MarkFlagRequired("dir")
	renameCmd.MarkFlagRequired("src")
	renameCmd.MarkFlagRequired("dst")

	// 将子命令添加到根命令
	rootCmd.AddCommand(clientCmd)
	rootCmd.AddCommand(android2pcCmd)
	rootCmd.AddCommand(coverCmd)
	rootCmd.AddCommand(archiveCmd)
	rootCmd.AddCommand(renameCmd)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	// 处理 -v/--version 标志
	rootCmd.SetContext(context.TODO())
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
