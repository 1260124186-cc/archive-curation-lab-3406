package domain

import "strings"

type Role string

const (
	RoleCollector Role = "collector"
	RoleEditor    Role = "editor"
	RoleReviewer  Role = "reviewer"
	RoleVisitor   Role = "visitor"
)

func ValidRole(role Role) bool {
	switch role {
	case RoleCollector, RoleEditor, RoleReviewer, RoleVisitor:
		return true
	default:
		return false
	}
}
func CanSubmit(role Role) bool    { return role == RoleCollector || role == RoleEditor }
func CanReview(role Role) bool    { return role == RoleReviewer || role == RoleEditor }
func CanPublish(role Role) bool   { return role == RoleEditor }
func ParseRole(value string) Role { return Role(strings.ToLower(strings.TrimSpace(value))) }
