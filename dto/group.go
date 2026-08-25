package dto

// 群成员加入 和退出
type GroupData struct {
	Timestamp    int    `json:"timestamp"`     //事件时间戳（Unix 秒）
	GroupOpenid  string `json:"group_openid"`  // 群 OpenID
	MemberOpenid string `json:"member_openid"` // 新加入成员的 OpenID
	UserOpenid   string `json:"user_openid"`   //新成员的用户 OpenID（跨应用统一标识，可能为空）
}

//  GroupJoinData 用户申请加群事件

type GroupJoinData struct {
	GroupOpenid   string           `json:"group_openid"`    // 群OpenID
	JoinRequestId string           `json:"join_request_id"` //申请ID,需要在申请接口回传
	RiskTips      string           `json:"risk_tips"`       //安全提示语；可疑消息直接返回 warning_tips；普通消息命中 sec_risk_rules 时返回 top_tips
	UnionOpenid   string           `json:"union_openid"`    // 用户在应用/开放平台下的统一标识（如有）
	MemberOpenid  string           `json:"member_openid"`   // 申请人 openid
	Username      string           `json:"username"`        //申请人昵称
	ApplyAt       string           `json:"apply_at"`        //申请时间戳（RFC3339 格式）
	ApplySource   string           `json:"apply_source"`    //申请来源：self_apply 主动申请，invited 被邀请
	InvitedBy     string           `json:"invited_by"`      //邀请人 openid（apply_source=invited 时有效）
	Bot           bool             `json:"bot"`             //是否为机器人账号
	VerifyInfo    VerifyInfoData   `json:"verify_info"`     //用户入群验证方式
	AutoApproved  AutoApprovedData `json:"auto_approved"`   //自动审批通过的扩展信息, 只有在下行事件中会携带。
}

type VerifyInfoData struct {
	Method        string       `json:"method"`         //入群验证方式：verify_message / admin_review_qa
	VerifyMessage string       `json:"verify_message"` //验证消息内容；仅 auth_type=verify_message 时可能携带
	ReviewQaList  ReviewQAData `json:"review_qa_list"` //问答列表；仅 auth_type=admin_review_qa 时可能携带
}

type ReviewQAData struct {
	Question string `json:"question"` //管理员设置的问题
	Answer   string `json:"answer"`   //申请人填写的答案
}
type AutoApprovedData struct {
	StrategyId string `json:"strategy_id"` // 自动审批通过的策略ID
}

// 入群申请列表拉取

type JoinRequestList struct {
	List       JoinRequestData `json:"list"`        // 申请列表
	NextCursor string          `json:"next_cursor"` // 分页游标，下一页的起始位置，若没有更多数据则为空
}

// 入群申请列表拉取
type JoinRequestData struct {
	JoinRequestId string         `json:"join_request_id"` //申请ID,需要在申请接口回传
	RiskTips      string         `json:"risk_tips"`       //安全提示语；可疑消息直接返回 warning_tips；普通消息命中 sec_risk_rules 时返回 top_tips
	UnionOpenid   string         `json:"union_openid"`    // 用户在应用/开放平台下的统一标识（如有）
	MemberOpenid  string         `json:"member_openid"`   // 申请人 openid
	Username      string         `json:"username"`        //申请人昵称
	ApplyAt       string         `json:"apply_at"`        //申请时间戳（RFC3339 格式）
	ApplySource   string         `json:"apply_source"`    //申请来源：self_apply 主动申请，invited 被邀请
	InvitedBy     string         `json:"invited_by"`      //邀请人 openid（apply_source=invited 时有效）
	Bot           bool           `json:"bot"`             //是否为机器人账号
	VerifyInfo    VerifyInfoData `json:"verify_info"`     //用户入群验证方式
}

// 入群申请审批 URl POST 请求
type GroupJoinRequestApprovalData struct {
	Op            string `json:"op"`
	JoinRequestId string `json:"join_request_id"`
}
