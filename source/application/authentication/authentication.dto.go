package authentication

import "app/source/dependencies/pipe"

type registration struct {
	Email    pipe.Text `json:"email" binding:"required,email,max=254"`
	Password string    `json:"password" binding:"required,min=8,maxbytes=72"`
	FullName pipe.Text `json:"fullName" binding:"required,max=100"`
	Code     pipe.Text `json:"code" binding:"required,len=6,number"`
}

type recipient struct {
	Email pipe.Text `json:"email" binding:"required,email,max=254"`
}

type credentials struct {
	Email    pipe.Text `json:"email" binding:"required"`
	Password string    `json:"password" binding:"required"`
}

type passwordChange struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required,min=8,maxbytes=72"`
}

type passwordReset struct {
	Email       pipe.Text `json:"email" binding:"required"`
	Code        pipe.Text `json:"code" binding:"required,len=6,number"`
	NewPassword string    `json:"newPassword" binding:"required,min=8,maxbytes=72"`
}

type googleStart struct {
	Next string `form:"next" binding:"omitempty,startswith=/,max=1000"`
}

type googleAnswer struct {
	Code  string `form:"code"`
	State string `form:"state"`
	Error string `form:"error"`
}

type session struct {
	AccessToken  string `json:"accessToken"`
	refreshToken string
}
