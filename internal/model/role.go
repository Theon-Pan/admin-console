package model

import "time"

type Roles []*Role

type Role struct {
	ID                int        `json:"id"`
	RoleID            int64      `json:"roleId"`
	RoleName          string     `json:"roleName"`
	RoleKey           string     `json:"roleKey"`
	RoleSort          int        `json:"roleSort"`
	DataScope         *string    `json:"dataScope"`
	MenuCheckStrictly bool       `json:"menuCheckStrictly"`
	DeptCheckStrictly bool       `json:"deptCheckStrictly"`
	Status            string     `json:"status"`
	DelFlag           bool       `json:"delFlag"`
	CreateBy          string     `json:"createBy"`
	CreateTime        *time.Time `json:"createTime"`
	UpdateBy          *string    `json:"updateBy"`
	UpdateTime        *time.Time `json:"updateTime"`
	Remark            *string    `json:"remark"`
}

type RoleCreationRequest struct {
	RoleID            int64      `json:"roleId"`
	RoleName          string     `json:"roleName"`
	RoleKey           string     `json:"roleKey"`
	RoleSort          int        `json:"roleSort"`
	DataScope         *string    `json:"dataScope"`
	MenuCheckStrictly bool       `json:"menuCheckStrictly"`
	DeptCheckStrictly bool       `json:"deptCheckStrictly"`
	Status            string     `json:"status"`
	DelFlag           bool       `json:"delFlag"`
	CreateBy          string     `json:"createBy"`
	CreateTime        *time.Time `json:"createTime"`
	UpdateBy          *string    `json:"updateBy"`
	UpdateTime        *time.Time `json:"updateTime"`
	Remark            *string    `json:"remark"`
}

type RoleModificationRequest struct {
	ID                *int       `json:"id"`
	RoleID            *int64     `json:"roleId"`
	RoleName          *string    `json:"roleName"`
	RoleKey           *string    `json:"roleKey"`
	RoleSort          *int       `json:"roleSort"`
	DataScope         *string    `json:"dataScope"`
	MenuCheckStrictly *bool      `json:"menuCheckStrictly"`
	DeptCheckStrictly *bool      `json:"deptCheckStrictly"`
	Status            *string    `json:"status"`
	DelFlag           *bool      `json:"delFlag"`
	CreateBy          *string    `json:"createBy"`
	CreateTime        *time.Time `json:"createTime"`
	UpdateBy          *string    `json:"updateBy"`
	UpdateTime        *time.Time `json:"updateTime"`
	Remark            *string    `json:"remark"`
}
