package model

import "time"

type Posts []*Post

// Generated on 2026-12-11 for model Post.
type Post struct {
	ID         int        `json:"id"`
	PostID     int64      `json:"postId"`
	PostCode   string     `json:"postCode"`
	PostName   string     `json:"postName"`
	PostSort   int        `json:"postSort"`
	Status     string     `json:"status"`
	CreateBy   string     `json:"createBy"`
	CreateTime time.Time  `json:"createTime"`
	UpdateBy   *string    `json:"updateBy"`
	UpdateTime *time.Time `json:"updateTime"`
	Remark     *string    `json:"remark"`
}

type PostCreationRequest struct {
	PostID     int64      `json:"postId"`
	PostCode   string     `json:"postCode"`
	PostName   string     `json:"postName"`
	PostSort   int        `json:"postSort"`
	Status     string     `json:"status"`
	CreateBy   string     `json:"createBy"`
	CreateTime time.Time  `json:"createTime"`
	UpdateBy   *string    `json:"updateBy"`
	UpdateTime *time.Time `json:"updateTime"`
	Remark     *string    `json:"remark"`
}

type PostModificationRequest struct {
	ID         *int       `json:"id"`
	PostID     *int64     `json:"postId"`
	PostCode   *string    `json:"postCode"`
	PostName   *string    `json:"postName"`
	PostSort   *int       `json:"postSort"`
	Status     *string    `json:"status"`
	CreateBy   *string    `json:"createBy"`
	CreateTime *time.Time `json:"createTime"`
	UpdateBy   *string    `json:"updateBy"`
	UpdateTime *time.Time `json:"updateTime"`
	Remark     *string    `json:"remark"`
}
