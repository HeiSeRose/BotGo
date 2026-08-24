package dto

// 群成员加入
type GroupData struct {
	Timestamp    int    `json:"timestamp"`     //事件时间戳（Unix 秒）
	GroupOpenid  string `json:"group_openid"`  // 群 OpenID
	MemberOpenid string `json:"member_openid"` // 新加入成员的 OpenID
	UserOpenid   string `json:"user_openid"`   //新成员的用户 OpenID（跨应用统一标识，可能为空）
}
