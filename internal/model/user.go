package model

import "time"

type Users []*User

// User represents a user record in the database
type User struct {
	ID          int        `json:"id"`
	UserID      int64      `json:"userId"`
	Username    string     `json:"userName"`
	Nickname    *string    `json:"nickName"`
	Email       *string    `json:"email"`
	Phonenumber *string    `json:"phonenumber"`
	Password    *string    `json:"-"`
	IsAdmin     bool       `json:"is_admin"`
	LastLoginAt *time.Time `json:"last_login_at"`
	Remark      *string    `json:"remark"`
	DeptID      int64      `json:"deptId"`
	UserType    *string    `json:"user_type"`
	Sex         *string    `json:"sex"`
	Avatar      *string    `json:"avatar"`
	Status      *string    `json:"status"`
	DelFlag     bool       `json:"delFlag"`
}

// UserCreationRequest represents the request structure for creating a new user
type UserCreationRequest struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	Email       string `json:"email"`
	Phonenumber string `json:"phonenumber"`
	Password    string `json:"password"`
	IsAdmin     bool   `json:"is_admin"`
	Remark      string `json:"remark"`
}

// UserModificationRequest represents the request structure for updating a user
type UserModificationRequest struct {
	ID          *int       `json:"id"`
	UserID      *int64     `json:"user_id"`
	Username    *string    `json:"username"`
	Nickname    *string    `json:"nickname"`
	Email       *string    `json:"email"`
	Phonenumber *string    `json:"phonenumber"`
	Password    *string    `json:"password"`
	IsAdmin     *bool      `json:"is_admin"`
	LastLoginAt *time.Time `json:"last_login_at"`
	Remark      *string    `json:"remark"`
}
