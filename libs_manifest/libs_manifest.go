// Package libs_manifest 定义 libs_build 构建的原生库产物清单结构，
// 清单文件位于 libs/<库名>/<goos>/<arch>/ 下。
//
// FLTK 的清单由既有的 fltk_build 维护，结构保持不变；本包只服务 FLTK 之外的库，
// 字段是既有清单的超集，老读取方遇到新字段直接忽略。
package libs_manifest

import "encoding/json"

// FileName 是每个产物目录下的清单文件名。
const FileName = "fltk2go.manifest.json"

// Target 描述产物对应的编译目标。
type Target struct {
	GOOS    string `json:"goos"`
	OutArch string `json:"out_arch"` // amd64 / arm64 / universal / ...
}

// Build 描述产物的构建过程信息。
type Build struct {
	Toolchain string `json:"toolchain"`
	Date      string `json:"date"`
	GitRev    string `json:"git_rev"`
}

// Artifacts 描述产物目录下的文件。
type Artifacts struct {
	Libs    []string `json:"libs"`    // 静态库文件名
	Headers []string `json:"headers"` // 相对产物目录的头文件路径
}

// Manifest 是单个库、单个编译目标的产物清单。
type Manifest struct {
	Module        string    `json:"module"`
	Library       string    `json:"library"`        // 与 libs/<库名>/ 目录同名
	SourceRepo    string    `json:"source_repo"`    // 上游仓库或发布包地址
	SourceVersion string    `json:"source_version"` // 上游 tag 或 release 版本
	SourceDigest  string    `json:"source_digest"`  // 预编译发布包的 sha256，从源码构建时为空
	Target        Target    `json:"target"`
	Build         Build     `json:"build"`
	Artifacts     Artifacts `json:"artifacts"`
}

// MustMarshal 按仓库既有清单的缩进格式序列化，序列化失败直接 panic：
// 结构体字段全部可序列化，出错说明结构被改坏了，不该继续写文件。
func MustMarshal(m *Manifest) []byte {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		panic("libs_manifest: marshal manifest: " + err.Error())
	}
	return b
}
