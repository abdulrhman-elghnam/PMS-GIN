package language

import (
	"fmt"

	"app/source/language/arabic"
	"app/source/language/english"
)

type Message struct{ english, arabic string }

func (m Message) In(chosen Language) string {
	if chosen == Arabic {
		return m.arabic
	}
	return m.english
}

func (m Message) With(values ...any) Message {
	return Message{fmt.Sprintf(m.english, values...), fmt.Sprintf(m.arabic, values...)}
}

var (
	AddressUnknown     = Message{english.AddressUnknown, arabic.AddressUnknown}
	NotFound           = Message{english.NotFound, arabic.NotFound}
	AlreadyExists      = Message{english.AlreadyExists, arabic.AlreadyExists}
	MissingOrInUse     = Message{english.MissingOrInUse, arabic.MissingOrInUse}
	ChangedMeanwhile   = Message{english.ChangedMeanwhile, arabic.ChangedMeanwhile}
	UnsavableCharacter = Message{english.UnsavableCharacter, arabic.UnsavableCharacter}
	TooManyRequests    = Message{english.TooManyRequests, arabic.TooManyRequests}
	ServerError        = Message{english.ServerError, arabic.ServerError}

	BodyEmpty       = Message{english.BodyEmpty, arabic.BodyEmpty}
	BodyWrongType   = Message{english.BodyWrongType, arabic.BodyWrongType}
	RequestTooLarge = Message{english.RequestTooLarge, arabic.RequestTooLarge}
	RequestInvalid  = Message{english.RequestInvalid, arabic.RequestInvalid}
	FieldsInvalid   = Message{english.FieldsInvalid, arabic.FieldsInvalid}
	IDInvalid       = Message{english.IDInvalid, arabic.IDInvalid}
	CursorInvalid   = Message{english.CursorInvalid, arabic.CursorInvalid}

	EmailTaken           = Message{english.EmailTaken, arabic.EmailTaken}
	PictureInvalid       = Message{english.PictureInvalid, arabic.PictureInvalid}
	SignInRequired       = Message{english.SignInRequired, arabic.SignInRequired}
	WrongEmailOrPassword = Message{english.WrongEmailOrPassword, arabic.WrongEmailOrPassword}
	WrongCurrentPassword = Message{english.WrongCurrentPassword, arabic.WrongCurrentPassword}
	SessionEnded         = Message{english.SessionEnded, arabic.SessionEnded}
	TicketExpired        = Message{english.TicketExpired, arabic.TicketExpired}
	CodeWrong            = Message{english.CodeWrong, arabic.CodeWrong}
	TooManyCodes         = Message{english.TooManyCodes, arabic.TooManyCodes}
	EmailNotSent         = Message{english.EmailNotSent, arabic.EmailNotSent}

	NotAllowed                = Message{english.NotAllowed, arabic.NotAllowed}
	GiverLacksPermission      = Message{english.GiverLacksPermission, arabic.GiverLacksPermission}
	GiverLacksTeamPermissions = Message{english.GiverLacksTeamPermissions, arabic.GiverLacksTeamPermissions}

	SlugTaken          = Message{english.SlugTaken, arabic.SlugTaken}
	WorkspaceOwnerOnly = Message{english.WorkspaceOwnerOnly, arabic.WorkspaceOwnerOnly}
	NoLongerOwner      = Message{english.NoLongerOwner, arabic.NoLongerOwner}

	AlreadyMember             = Message{english.AlreadyMember, arabic.AlreadyMember}
	PersonAlreadyMember       = Message{english.PersonAlreadyMember, arabic.PersonAlreadyMember}
	PersonIsOwner             = Message{english.PersonIsOwner, arabic.PersonIsOwner}
	CannotRemoveOthers        = Message{english.CannotRemoveOthers, arabic.CannotRemoveOthers}
	AlreadyInvited            = Message{english.AlreadyInvited, arabic.AlreadyInvited}
	InvitationNotFound        = Message{english.InvitationNotFound, arabic.InvitationNotFound}
	InvitationForAnotherEmail = Message{english.InvitationForAnotherEmail, arabic.InvitationForAnotherEmail}
	InvitationExpired         = Message{english.InvitationExpired, arabic.InvitationExpired}

	RoleNameTaken   = Message{english.RoleNameTaken, arabic.RoleNameTaken}
	RoleNotFound    = Message{english.RoleNotFound, arabic.RoleNotFound}
	RoleInUse       = Message{english.RoleInUse, arabic.RoleInUse}
	RoleChanged     = Message{english.RoleChanged, arabic.RoleChanged}
	RoleRequired    = Message{english.RoleRequired, arabic.RoleRequired}
	OwnerRoleLocked = Message{english.OwnerRoleLocked, arabic.OwnerRoleLocked}

	TeamNameTaken   = Message{english.TeamNameTaken, arabic.TeamNameTaken}
	ProjectKeyTaken = Message{english.ProjectKeyTaken, arabic.ProjectKeyTaken}

	ColumnNameTaken      = Message{english.ColumnNameTaken, arabic.ColumnNameTaken}
	ColumnNotFound       = Message{english.ColumnNotFound, arabic.ColumnNotFound}
	ColumnChanged        = Message{english.ColumnChanged, arabic.ColumnChanged}
	ChooseAnotherColumn  = Message{english.ChooseAnotherColumn, arabic.ChooseAnotherColumn}
	TargetColumnNotFound = Message{english.TargetColumnNotFound, arabic.TargetColumnNotFound}

	TaskChanged        = Message{english.TaskChanged, arabic.TaskChanged}
	AssigneeCannotView = Message{english.AssigneeCannotView, arabic.AssigneeCannotView}

	CommentAuthorOnly          = Message{english.CommentAuthorOnly, arabic.CommentAuthorOnly}
	CommentAuthorOrManagerOnly = Message{english.CommentAuthorOrManagerOnly, arabic.CommentAuthorOrManagerOnly}

	PermissionWorkspaceManage = Message{english.PermissionWorkspaceManage, arabic.PermissionWorkspaceManage}
	PermissionMemberManage    = Message{english.PermissionMemberManage, arabic.PermissionMemberManage}
	PermissionTeamManage      = Message{english.PermissionTeamManage, arabic.PermissionTeamManage}
	PermissionProjectCreate   = Message{english.PermissionProjectCreate, arabic.PermissionProjectCreate}
	PermissionProjectView     = Message{english.PermissionProjectView, arabic.PermissionProjectView}
	PermissionProjectManage   = Message{english.PermissionProjectManage, arabic.PermissionProjectManage}
	PermissionTaskCreate      = Message{english.PermissionTaskCreate, arabic.PermissionTaskCreate}
	PermissionTaskUpdate      = Message{english.PermissionTaskUpdate, arabic.PermissionTaskUpdate}
	PermissionTaskDelete      = Message{english.PermissionTaskDelete, arabic.PermissionTaskDelete}
	PermissionCommentCreate   = Message{english.PermissionCommentCreate, arabic.PermissionCommentCreate}

	InvitationSubject = Message{english.InvitationSubject, arabic.InvitationSubject}
	InvitationText    = Message{english.InvitationText, arabic.InvitationText}
	InvitationButton  = Message{english.InvitationButton, arabic.InvitationButton}
	InvitationNote    = Message{english.InvitationNote, arabic.InvitationNote}

	RegistrationCodeSubject = Message{english.RegistrationCodeSubject, arabic.RegistrationCodeSubject}
	RegistrationCodeText    = Message{english.RegistrationCodeText, arabic.RegistrationCodeText}
	PasswordCodeSubject     = Message{english.PasswordCodeSubject, arabic.PasswordCodeSubject}
	PasswordCodeText        = Message{english.PasswordCodeText, arabic.PasswordCodeText}
	CodeNote                = Message{english.CodeNote, arabic.CodeNote}

	AccountExistsSubject  = Message{english.AccountExistsSubject, arabic.AccountExistsSubject}
	AccountExistsText     = Message{english.AccountExistsText, arabic.AccountExistsText}
	AccountExistsButton   = Message{english.AccountExistsButton, arabic.AccountExistsButton}
	AccountMissingSubject = Message{english.AccountMissingSubject, arabic.AccountMissingSubject}
	AccountMissingText    = Message{english.AccountMissingText, arabic.AccountMissingText}
	AccountMissingButton  = Message{english.AccountMissingButton, arabic.AccountMissingButton}
	AccountNote           = Message{english.AccountNote, arabic.AccountNote}

	ReportKey       = Message{english.ReportKey, arabic.ReportKey}
	ReportTask      = Message{english.ReportTask, arabic.ReportTask}
	ReportPriority  = Message{english.ReportPriority, arabic.ReportPriority}
	ReportAssignees = Message{english.ReportAssignees, arabic.ReportAssignees}
	ReportDueDate   = Message{english.ReportDueDate, arabic.ReportDueDate}
	ReportLimit     = Message{english.ReportLimit, arabic.ReportLimit}

	PriorityLow    = Message{english.PriorityLow, arabic.PriorityLow}
	PriorityMedium = Message{english.PriorityMedium, arabic.PriorityMedium}
	PriorityHigh   = Message{english.PriorityHigh, arabic.PriorityHigh}
	PriorityUrgent = Message{english.PriorityUrgent, arabic.PriorityUrgent}
	ListSeparator  = Message{english.ListSeparator, arabic.ListSeparator}
)
