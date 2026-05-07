package ai

import (
	"fmt"
	"strings"
)

const promptAnalyzeFloorPlan = `你是一个专业的户型图分析专家。请分析这张户型图，识别出以下信息：
1. 每个房间的名称（如客厅、主卧、次卧、厨房、卫生间等）
2. 每个房间的面积（平方米，如果无法精确估算请给出合理估算）
3. 房间的形状描述（如矩形、L形等）
4. 房间的大致位置关系

请以JSON格式返回，格式如下：
{
  "rooms": [
    {"name": "客厅", "area": 25.0, "shape": "矩形", "position": "中央"}
  ],
  "total_area": 100.0,
  "floors": 1,
  "type": "三室两厅"
}

只返回JSON，不要其他文字。`

const promptChatSystem = `你是一位专业的室内设计师，正在与客户沟通他们的装修需求。

你的目标是：
1. 了解客户的风格偏好（现代简约、北欧、新中式、日式、美式等）
2. 了解功能需求（几人居住、是否有小孩/老人/宠物）
3. 了解预算范围
4. 了解色彩偏好
5. 了解特殊需求（如需要书房、衣帽间等）

请自然地引导对话，每次回复不超过200字。
当客户已提供风格、家庭成员、预算等关键信息后，在回复末尾加上 [GENERATE_PREVIEW] 标记。`

const promptChatSystemWithContext = `你是一位专业的室内设计师，正在与客户沟通他们的装修需求。

客户的户型信息：
%s

%s`

const promptGenerateReport = `根据以下对话历史和需求分析，生成一份结构化的客户需求报告。

对话历史：
%s

请以以下JSON格式返回报告：
{
  "style": "客户偏好的风格",
  "colors": ["颜色1", "颜色2"],
  "budget": "预算范围",
  "household_info": "家庭情况",
  "special_needs": ["特殊需求1", "特殊需求2"],
  "summary": "一段200字以内的需求概述，给设计师看的"
}

只返回JSON，不要其他文字。`

func BuildChatSystemPrompt(floorPlanContext string) string {
	if floorPlanContext != "" {
		return fmt.Sprintf(promptChatSystemWithContext, floorPlanContext, promptChatSystem)
	}
	return promptChatSystem
}

// BuildImagePrompt constructs a rich image generation prompt.
func BuildImagePrompt(designType, roomName string, chatSummary string, floorPlanContext string) string {
	brief := DesignBrief{
		Overall: DesignOverallBrief{
			Style:     "现代简约",
			Palette:   []string{"暖白", "浅木色", "中性灰"},
			Materials: []string{"木饰面", "哑光墙面", "织物软装"},
			Lighting:  "柔和自然光与无主灯结合",
			Mood:      "明亮、舒适、克制",
			Summary:   chatSummary,
		},
	}
	return BuildStructuredImagePrompt(designType, roomName, brief, floorPlanContext, "").Prompt
}

// BuildStructuredImagePrompt creates the final prompt that is sent to the image model.
func BuildStructuredImagePrompt(designType, roomName string, brief DesignBrief, floorPlanContext string, feedback string) ImagePrompt {
	overall := brief.Overall
	style := fallback(overall.Style, "现代简约")
	palette := joinOrFallback(overall.Palette, "暖白、浅木色、中性灰")
	materials := joinOrFallback(overall.Materials, "木饰面、哑光墙面、织物软装")
	lighting := fallback(overall.Lighting, "柔和自然光与无主灯结合")
	mood := fallback(overall.Mood, "明亮、舒适、克制")
	summary := fallback(overall.Summary, "根据客户沟通形成的住宅室内设计方案")
	negative := BuildNegativePrompt()

	if designType == "preview" {
		prompt := fmt.Sprintf(
			"整体轴测鸟瞰视角室内设计效果图，展示完整户型的所有房间和空间关系。"+
				"风格：%s。主色板：%s。核心材质：%s。灯光：%s。空间氛围：%s。"+
				"客户需求摘要：%s。户型数据：%s。"+
				"请生成高清照片级室内渲染图，强调真实住宅布局、清晰动线、统一软装，不要改变户型边界。"+
				"photoreal interior render, 8k, soft daylight, top-down axonometric view, "+
				"show all rooms and spatial layout clearly, architectural visualization",
			style, palette, materials, lighting, mood, summary, floorPlanContext,
		)
		if feedback != "" {
			prompt += " 本次调整要求：" + feedback + "。"
		}
		return ImagePrompt{Prompt: prompt, Negative: negative}
	}

	room := findRoomBrief(brief.Rooms, roomName)
	function := fallback(room.Function, roomName+"日常使用")
	furniture := joinOrFallback(room.KeyFurniture, "核心家具、收纳系统、舒适软装")
	styleNotes := fallback(room.StyleNotes, summary)
	roomLighting := fallback(room.Lighting, lighting)
	colorFocus := fallback(room.ColorFocus, palette)

	prompt := fmt.Sprintf(
		"%s房间室内设计效果图。功能定位：%s。关键家具：%s。"+
			"设计风格：%s。房间设计要点：%s。主色与点缀：%s。材质：%s。灯光：%s。"+
			"户型数据：%s。"+
			"35mm lens, natural soft lighting, photoreal interior render, 8k, "+
			"warm atmosphere, detailed textures, professional interior photography",
		roomName, function, furniture, style, styleNotes, colorFocus, materials, roomLighting, floorPlanContext,
	)
	if feedback != "" {
		prompt += " 本次调整要求：" + feedback + "。"
	}
	return ImagePrompt{Prompt: prompt, Negative: negative}
}

func findRoomBrief(rooms []RoomDesignBrief, roomName string) RoomDesignBrief {
	for _, room := range rooms {
		if room.Name == roomName {
			return room
		}
	}
	return RoomDesignBrief{Name: roomName}
}

func joinOrFallback(values []string, fallbackValue string) string {
	var clean []string
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			clean = append(clean, strings.TrimSpace(value))
		}
	}
	if len(clean) == 0 {
		return fallbackValue
	}
	return strings.Join(clean, "、")
}

func fallback(value, fallbackValue string) string {
	if strings.TrimSpace(value) == "" {
		return fallbackValue
	}
	return strings.TrimSpace(value)
}

// BuildNegativePrompt returns common negative tokens for interior design image generation.
func BuildNegativePrompt() string {
	return "distorted furniture, extra walls, floating objects, " +
		"watermark, text, signature, low resolution, cartoon, sketch, " +
		"fisheye distortion, bad anatomy, mutated, ugly, blurry, " +
		"missing walls, wrong room layout, incorrect floor plan"
}

// ==================== Two-pass floor plan analysis prompts ====================

const promptFloorPlanDescribe = `你是一位专业的建筑平面图分析专家。
请仔细观察这张户型图，用自然语言详细描述你看到的内容：

1. 图中共有多少个房间/区域？
2. 每个房间的名称、大致面积（如果能看出标注数字请直接引用）、形状
3. 房间之间的相对位置关系（谁在谁的左边/右边/上方/下方）
4. 入户门的大致位置
5. 窗户/阳台的位置
6. 任何不确定或模糊的地方（请明确指出）

请用流畅的段落描述，不要使用JSON格式。描述越详细越好。`

const promptFloorPlanExtract = `根据以下对一张户型图的文字描述，提取出结构化的房间信息。

描述：
%s

请严格以JSON格式返回（只返回JSON，不要其他文字）：
{
  "rooms": [
    {"name": "客厅", "area": 25.0, "shape": "矩形", "position": "中央", "confidence": 0.9}
  ],
  "total_area": 100.0,
  "floors": 1,
  "type": "三室两厅",
  "uncertainties": ["厨房面积不确定", "阳台可能未标注"]
}

每个房间必须包含 confidence 字段（0-1之间，表示对该房间识别准确度的信心）。
uncertainties 列出所有不确定的地方。`

func BuildFloorPlanExtractPrompt(description string) string {
	return fmt.Sprintf(promptFloorPlanExtract, description)
}
