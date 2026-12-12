// Package controller reconciles device bindings against Home Assistant.
package controller

import (
	"regexp"
	"strings"
)

// Field managers. These strings are the ownership model: the API server
// records which manager last set each field, so "who owns this?" is answerable
// with kubectl get -o yaml --show-managed-fields and needs no bookkeeping of
// ours.
const (
	// ManagerHomeAssistant owns every field a command from Home Assistant
	// wrote into a target object.
	ManagerHomeAssistant = "home-assistant"
	// ManagerKubeassistant owns the controller's own bookkeeping: a binding's
	// status.
	ManagerKubeassistant = "kubeassistant"
	// ManagerCommands owns status.commands of a binding: the commands Home Assistant sent. It is not
	// ManagerKubeassistant because the reconciler's apply would take the list away, as an apply
	// removes what its manager owned and no longer sets.
	ManagerCommands = "kubeassistant-commands"
)

// sanitizeTestName turns a Go test name into a valid namespace name.
var nonNamespaceChar = regexp.MustCompile(`[^a-z0-9-]`)

func sanitizeTestName(name string) string {
	lowered := strings.ToLower(name)
	sanitized := nonNamespaceChar.ReplaceAllString(lowered, "-")
	sanitized = strings.Trim(sanitized, "-")
	const maxNamespaceStem = 50
	if len(sanitized) > maxNamespaceStem {
		sanitized = strings.Trim(sanitized[:maxNamespaceStem], "-")
	}
	return sanitized
}
