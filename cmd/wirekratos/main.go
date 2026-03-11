// wirekratos: Wire workspace mode fix package with Kratos integration
// Auto removes -mod=mod flag from Wire-generated files to resolve workspace issues
//
// wirekratos: Kratos 集成的 Wire workspace 模式修复包
// 自动移除 Wire 生成文件中的 -mod=mod 标志，解决 workspace 问题
package main

import (
	"flag"
	"path/filepath"

	"github.com/yylego/erero"
	"github.com/yylego/kratos-wire/internal/utils"
	"github.com/yylego/kratos-wire/wirekratos"
	"github.com/yylego/runpath"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

func main() {
	// Log current execution path
	// 记录当前执行路径
	zaplog.LOG.Info("main", zap.String("path", runpath.PARENT.Path()))

	// Define command flags
	// 定义命令标志
	var path string      // Absolute path to wire_gen.go // wire_gen.go 绝对路径
	var name string      // Relative path to wire_gen.go // wire_gen.go 相对路径
	var framework string // Framework name (e.g., kratos) // 框架名称（如 kratos）
	var debug bool       // Enable debug output // 启用调试输出
	flag.StringVar(&path, "path", "", "absolute_path. example: /Users/admin/xx/xx/xx/project/cmd/project/wire_gen.go")
	flag.StringVar(&name, "name", "", "relative_path. example: cmd/project/wire_gen.go")
	flag.StringVar(&framework, "framework", "", "framework name. example: kratos")
	flag.BoolVar(&debug, "debug", false, "debug mode")
	flag.Parse()

	// Log command arguments
	// 记录命令参数
	zaplog.LOG.Info("args", zap.String("path", path), zap.String("name", name), zap.String("framework", framework), zap.Bool("debug", debug))

	// Derive wire_gen.go path from various inputs
	// 从各种输入派生 wire_gen.go 路径
	if path == "" {
		switch {
		case name != "":
			// Use relative path from current DIR // 使用当前 DIR 的相对路径
			path = filepath.Join(utils.PWD(), name)
		case framework != "":
			// Auto detect path based on framework // 基于框架自动检测路径
			switch framework {
			case "kratos":
				path = wirekratos.DeriveKratosProjectWireGenPath()
			default:
				panic(erero.New("wrong param"))
			}
		default:
			panic(erero.New("wrong param"))
		}
	}
	zaplog.LOG.Info("derive-wire_gen-path", zap.String("path", path))

	// Replace Wire command line in the file
	// 替换文件中的 Wire 命令行
	wirekratos.ReplaceWireCommandLine(path, debug)
	zaplog.LOG.Info("done")
}
