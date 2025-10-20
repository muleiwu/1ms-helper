package mirror

import (
	"github.com/gookit/color"
	"github.com/muleiwu/axon"
	"github.com/muleiwu/axon/pkg/question"
)

// PositionManager 镜像位置管理器
type PositionManager struct{}

// ConfigureMirrorPosition 配置镜像位置（优先/兜底）的公共方法
func (pm PositionManager) ConfigureMirrorPosition(mirrorURL string, registryMirrors []interface{}) []interface{} {
	if pm.containsMirror(mirrorURL, registryMirrors) {
		var items []question.SelectionItem

		if registryMirrors[0].(string) == mirrorURL {
			color.Success.Println("✅ 检测到【毫秒镜像】已配置为优先使用")
			items = []question.SelectionItem{
				{Label: "保持优先使用", Description: "维持当前配置，毫秒镜像在第一位", Value: "keep"},
				{Label: "改为兜底使用", Description: "将毫秒镜像移到最后，其他镜像失败时才使用", Value: "fallback"},
			}
		} else if len(registryMirrors) > 1 && registryMirrors[len(registryMirrors)-1].(string) == mirrorURL {
			color.Success.Println("✅ 检测到【毫秒镜像】已配置为兜底使用")
			items = []question.SelectionItem{
				{Label: "保持兜底使用", Description: "维持当前配置，毫秒镜像在最后", Value: "keep"},
				{Label: "改为优先使用", Description: "将毫秒镜像移到第一位，优先通过毫秒加速", Value: "priority"},
			}
		} else {
			color.Notice.Println("⚠️  检测到【毫秒镜像】已配置，但不是优先或兜底位置")
			items = []question.SelectionItem{
				{Label: "保持不变", Description: "不修改当前配置", Value: "keep"},
				{Label: "优先使用", Description: "将毫秒镜像放在第一位，优先通过毫秒加速", Value: "priority"},
				{Label: "兜底使用", Description: "将毫秒镜像放在最后，其他镜像失败时才使用", Value: "fallback"},
			}
		}

		choice := axon.Selection("请选择:", items)

		if choice == "priority" { // 优先使用
			registryMirrors = append([]interface{}{mirrorURL}, pm.removeMirror(mirrorURL, registryMirrors)...)
			color.Success.Println("✅ 已设置毫秒镜像为优先使用")
		} else if choice == "fallback" { // 兜底使用
			registryMirrors = append(pm.removeMirror(mirrorURL, registryMirrors), mirrorURL)
			color.Success.Println("✅ 已设置毫秒镜像为兜底使用")
		} else { // 保持不变
			color.Info.Println("✓ 保持当前配置不变")
		}

	} else {
		color.Notice.Println("检测到未配置毫秒镜像")

		items := []question.SelectionItem{
			{Label: "优先使用", Description: "将毫秒镜像放在第一位，优先通过毫秒加速", Value: "priority"},
			{Label: "兜底使用", Description: "将毫秒镜像放在最后，其他镜像失败时才使用", Value: "fallback"},
		}
		choice := axon.Selection("请选择使用方式:", items)

		if choice == "priority" { // 优先使用
			registryMirrors = append([]interface{}{mirrorURL}, registryMirrors...)
			color.Success.Println("✅ 已设置毫秒镜像为优先使用")
		} else { // 兜底使用
			registryMirrors = append(registryMirrors, mirrorURL)
			color.Success.Println("✅ 已设置毫秒镜像为兜底使用")
		}
	}

	return registryMirrors
}

// containsMirror 检查镜像是否已配置
func (pm PositionManager) containsMirror(url string, mirrors []interface{}) bool {
	for _, mirror := range mirrors {
		if mirror.(string) == url {
			return true
		}
	}
	return false
}

// removeMirror 从列表中移除特定镜像
func (pm PositionManager) removeMirror(url string, mirrors []interface{}) []interface{} {
	var result []interface{}
	for _, mirror := range mirrors {
		if mirror != url {
			result = append(result, mirror)
		}
	}
	return result
}
