// Package codes 提供糖粒项目模块的 code 常量。
// 每个项目有对应的 code，调用对话接口时传入。
package codes

// ============================================================================
// 生活小助手版 (projectCode=2)
// ============================================================================

const (
	// HomeDaily 居家日常 - 收纳整理、房间布局、水电故障排查、除螨除霉、垃圾分类、搬家打包
	HomeDaily = "1779364163441-MKYFOv9w-7ea93514"

	// HandcraftRepair 手工与修理
	HandcraftRepair = "1779364163442-XBGLpw8x-8fb04625"

	// HabitBuilding 个人习惯养成
	HabitBuilding = "1779364163443-YCHMqx9y-9gc15736"

	// ApplianceRepair 电器/设备检修
	ApplianceRepair = "1779364163444-ZDINry0z-0hd26847"

	// WeatherOutfit 天气与出行适配
	WeatherOutfit = "1779364163445-AEJOsx1a-1ie37958"

	// WomenOutfit 穿搭（女版）
	WomenOutfit = "1779364163446-BFKPty2b-2jf48069"

	// Travel 出行旅游
	Travel = "1779364163447-CGLQuz3c-3kg59170"

	// ConsumptionFinance 消费与理财
	ConsumptionFinance = "1779364163448-DHMRva4d-4lh60281"

	// Dressing 穿衣打扮
	Dressing = "1779364163449-EINSwb5e-5mi71392"

	// PetCare 宠物照料
	PetCare = "1779364163450-FJOTxc6f-6nj82403"

	// PlantCare 绿植养护
	PlantCare = "1779364163451-GKPWyd7g-7ok93514"

	// EmotionRegulation 情绪调节
	EmotionRegulation = "1779364163452-HLQXze8h-8pl04625"

	// HealthCheck 身体状况初判
	HealthCheck = "1779364163453-IMRYaf9i-9qm15736"

	// Fitness 健康运动
	Fitness = "1779364163454-JNSZbg0j-0rn26847"

	// DietHealth 饮食健康
	DietHealth = "1779364163455-KOTach1k-1so37958"

	// PersonPlaceRecognition 人与场所识别
	PersonPlaceRecognition = "1779364163456-LPUBdi2l-2tp48069"

	// SocialConduct 人情世故
	SocialConduct = "1779364163457-MQVcej3m-3uq59170"

	// RelationshipEmotion 人际关系与情感
	RelationshipEmotion = "1779364163458-NRWDfk4n-4vr60281"
)

// All 返回所有模块 code 的列表。
func All() []string {
	return []string{
		HomeDaily, HandcraftRepair, HabitBuilding, ApplianceRepair,
		WeatherOutfit, WomenOutfit, Travel, ConsumptionFinance, Dressing,
		PetCare, PlantCare, EmotionRegulation, HealthCheck, Fitness,
		DietHealth, PersonPlaceRecognition, SocialConduct, RelationshipEmotion,
	}
}