package global

// Agent 晋升状态
const (
	PromotionStatusNotAllowed int32 = 0 // 不可申请晋升
	PromotionStatusAllowed    int32 = 1 // 可申请晋升
	PromotionStatusAssessing  int32 = 2 // 晋升考核中
)
