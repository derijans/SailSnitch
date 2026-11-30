// SPDX-License-Identifier: GPL-3.0-or-later

package prompt

import (
	"regexp"
	"strconv"
	"strings"

	"sailsnitch/agent/internal/protocol"
)

// Target is the main property a rule matches.
type Target string

// Targets offered on the prompt page. Every target except TargetApp
// covers all apps, as in OpenSnitch.
const (
	TargetApp     Target = "app"
	TargetCommand Target = "command"
	TargetHost    Target = "dest.host"
	TargetDomain  Target = "domain"
	TargetIP      Target = "dest.ip"
	TargetPort    Target = "dest.port"
	TargetUser    Target = "user.id"
	TargetProcess Target = "process.id"
)

// Field is a property that narrows a rule beyond its target.
type Field string

// Fields the prompt page offers as advanced options.
const (
	FieldHost     Field = "dest.host"
	FieldIP       Field = "dest.ip"
	FieldPort     Field = "dest.port"
	FieldUser     Field = "user.id"
	FieldProcess  Field = "process.id"
	FieldChecksum Field = "process.hash.md5"

	fieldDestination Field = "destination"
)

const (
	operandAppIdentity = "app.identity"
	operandCommand     = "process.command"
	operandList        = "list"
	typeSimple         = "simple"
	typeRegexp         = "regexp"
	typeList           = "list"
	domainNamePrefix   = "domain-"
)

type match struct {
	operator *protocol.Operator
	namePart string
}

func simpleMatch(operand, data string, sensitive bool) match {
	return match{
		operator: &protocol.Operator{Type: typeSimple, Operand: operand, Data: data, Sensitive: sensitive},
		namePart: data,
	}
}

func targetMatch(target Target, domain string, question Question) match {
	switch target {
	case TargetApp:
		return simpleMatch(operandAppIdentity, question.App(), true)
	case TargetCommand:
		return simpleMatch(operandCommand, commandLine(question.Connection), true)
	case TargetDomain:
		return domainMatch(domain)
	default:
		return fieldMatch(Field(target), question)
	}
}

func fieldMatch(field Field, question Question) match {
	if field == fieldDestination {
		field = FieldIP
		if question.Connection.GetDstHost() != "" {
			field = FieldHost
		}
	}
	return simpleMatch(string(field), fieldValue(field, question.Connection), false)
}

func fieldValue(field Field, connection *protocol.Connection) string {
	switch field {
	case FieldHost:
		return connection.GetDstHost()
	case FieldIP:
		return connection.GetDstIp()
	case FieldPort:
		return strconv.FormatUint(uint64(connection.GetDstPort()), 10)
	case FieldUser:
		return strconv.FormatUint(uint64(connection.GetUserId()), 10)
	case FieldProcess:
		return strconv.FormatUint(uint64(connection.GetProcessId()), 10)
	case FieldChecksum:
		return connection.GetProcessChecksums()[string(FieldChecksum)]
	default:
		return ""
	}
}

func domainMatch(domain string) match {
	return match{
		operator: &protocol.Operator{
			Type:    typeRegexp,
			Operand: string(FieldHost),
			Data:    `^(.*\.)?` + regexp.QuoteMeta(domain) + `$`,
		},
		namePart: domainNamePrefix + domain,
	}
}

func commandLine(connection *protocol.Connection) string {
	return strings.Join(connection.GetProcessArgs(), " ")
}

func combined(matches []match) *protocol.Operator {
	if len(matches) == 1 {
		return matches[0].operator
	}
	operators := make([]*protocol.Operator, 0, len(matches))
	for _, match := range matches {
		operators = append(operators, match.operator)
	}
	return &protocol.Operator{Type: typeList, Operand: operandList, List: operators}
}
