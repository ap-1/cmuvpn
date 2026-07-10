package sso

import (
	"encoding/json"
	"strings"
)

type idxResp struct {
	StateHandle string `json:"stateHandle"`
	Version     string `json:"version"`
	Remediation struct {
		Value []idxRemediation `json:"value"`
	} `json:"remediation"`
	CurrentAuthenticator struct {
		Value struct {
			ContextualData struct {
				ChallengeData struct {
					Challenge        string `json:"challenge"`
					UserVerification string `json:"userVerification"`
				} `json:"challengeData"`
			} `json:"contextualData"`
		} `json:"value"`
	} `json:"currentAuthenticator"`
	Success *struct {
		Name string `json:"name"`
		Href string `json:"href"`
	} `json:"success"`
	Messages *struct {
		Value []struct {
			Message string `json:"message"`
		} `json:"value"`
	} `json:"messages"`
}

type idxRemediation struct {
	Name  string     `json:"name"`
	Href  string     `json:"href"`
	Value []idxField `json:"value"`
}

type idxField struct {
	Name    string      `json:"name"`
	Options []idxOption `json:"options"`
}

type idxOption struct {
	Label string `json:"label"`
	Value struct {
		Form struct {
			Value []struct {
				Name  string          `json:"name"`
				Value json.RawMessage `json:"value"`
			} `json:"value"`
		} `json:"form"`
	} `json:"value"`
}

func (r *idxResp) remediation(name string) *idxRemediation {
	for i := range r.Remediation.Value {
		if r.Remediation.Value[i].Name == name {
			return &r.Remediation.Value[i]
		}
	}

	return nil
}

func (r *idxResp) messageText() string {
	if r.Messages == nil {
		return ""
	}

	var b []string
	for _, m := range r.Messages.Value {
		b = append(b, m.Message)
	}

	return strings.Join(b, "; ")
}

func remediationNames(r *idxResp) string {
	n := make([]string, 0, len(r.Remediation.Value))
	for _, rem := range r.Remediation.Value {
		n = append(n, rem.Name)
	}

	if len(n) == 0 {
		return "(none)"
	}

	return strings.Join(n, ",")
}
