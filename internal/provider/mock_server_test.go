// Copyright (c) 2026 Peter Parente
// SPDX-License-Identifier: MPL-2.0

package googleworkspace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	directory "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/chromepolicy/v1"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/groupssettings/v1"
)

const testCustomerID = "C0123456"

func TestMain(m *testing.M) {
	retryContextFunc = func(ctx context.Context, timeout time.Duration, f retry.RetryFunc) error {
		deadline := time.Now().Add(timeout)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			rerr := f()
			if rerr == nil {
				return nil
			}
			if !rerr.Retryable || time.Now().After(deadline) {
				return rerr.Err
			}
		}
	}
	_ = os.Setenv("GOOGLEWORKSPACE_CUSTOMER_ID", testCustomerID)
	os.Exit(m.Run())
}

type groupSettingsEntry struct {
	settings *groupssettings.Groups
	etag     string
}

type mockWorkspaceServer struct {
	mu       sync.Mutex
	server   *httptest.Server
	etagSeq  int
	idSeq    int64
	pageSize int

	domains             map[string]*directory.Domains
	domainAliases       map[string]*directory.DomainAlias
	groups              map[string]*directory.Group
	groupMembers        map[string]map[string]*directory.Member
	groupDerivedMembers map[string][]*directory.Member
	groupSettings       map[string]*groupSettingsEntry
	orgUnits            map[string]*directory.OrgUnit
	privileges          *directory.Privileges
	roles               map[string]*directory.Role
	roleAssignments     map[string]*directory.RoleAssignment
	schemas             map[string]*directory.Schema
	users               map[string]*directory.User
	policySchemas       map[string]*chromepolicy.GoogleChromePolicyVersionsV1PolicySchema
	chromePolicies      map[string]map[string]*chromepolicy.GoogleChromePolicyVersionsV1PolicyValue
	sendAsAliases       map[string]map[string]*gmail.SendAs
}

func newMockWorkspaceServer(t *testing.T) *mockWorkspaceServer {
	t.Helper()

	s := &mockWorkspaceServer{
		idSeq:               1000,
		domains:             map[string]*directory.Domains{},
		domainAliases:       map[string]*directory.DomainAlias{},
		groups:              map[string]*directory.Group{},
		groupMembers:        map[string]map[string]*directory.Member{},
		groupDerivedMembers: map[string][]*directory.Member{},
		groupSettings:       map[string]*groupSettingsEntry{},
		orgUnits:            map[string]*directory.OrgUnit{},
		privileges:          &directory.Privileges{Etag: `"priv-1"`},
		roles:               map[string]*directory.Role{},
		roleAssignments:     map[string]*directory.RoleAssignment{},
		schemas:             map[string]*directory.Schema{},
		users:               map[string]*directory.User{},
		policySchemas:       defaultMockChromePolicySchemas(),
		chromePolicies:      map[string]map[string]*chromepolicy.GoogleChromePolicyVersionsV1PolicyValue{},
		sendAsAliases:       map[string]map[string]*gmail.SendAs{},
	}

	s.server = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.server.Close)
	return s
}

func defaultMockChromePolicySchemas() map[string]*chromepolicy.GoogleChromePolicyVersionsV1PolicySchema {
	return map[string]*chromepolicy.GoogleChromePolicyVersionsV1PolicySchema{
		"chrome.users.MaxConnectionsPerProxy": {
			Name:              "customers/" + testCustomerID + "/policySchemas/chrome.users.MaxConnectionsPerProxy",
			SchemaName:        "chrome.users.MaxConnectionsPerProxy",
			PolicyDescription: "Sets maximum connections per proxy.",
			SupportUri:        "https://support.google.com/chrome/a/answer/1",
			Definition: &chromepolicy.Proto2FileDescriptorProto{
				Name:    "max_connections_per_proxy.proto",
				Package: "chrome.users",
				Syntax:  "proto3",
				MessageType: []*chromepolicy.Proto2DescriptorProto{
					{
						Name: "MaxConnectionsPerProxy",
						Field: []*chromepolicy.Proto2FieldDescriptorProto{
							{Name: "maxConnectionsPerProxy", Type: "TYPE_INT64"},
						},
					},
				},
			},
			FieldDescriptions: []*chromepolicy.GoogleChromePolicyVersionsV1PolicySchemaFieldDescription{
				{Field: "maxConnectionsPerProxy", Description: "Maximum number of connections."},
			},
			AccessRestrictions: []string{},
			Notices: []*chromepolicy.GoogleChromePolicyVersionsV1PolicySchemaNoticeDescription{
				{
					Field:                   "maxConnectionsPerProxy",
					NoticeValue:             "64",
					NoticeMessage:           "High value may affect memory.",
					AcknowledgementRequired: false,
				},
			},
		},
		"chrome.users.RestrictSigninToPattern": {
			Name:              "customers/" + testCustomerID + "/policySchemas/chrome.users.RestrictSigninToPattern",
			SchemaName:        "chrome.users.RestrictSigninToPattern",
			PolicyDescription: "Restricts sign-in to matching email pattern.",
			Definition: &chromepolicy.Proto2FileDescriptorProto{
				Name:    "restrict_signin.proto",
				Package: "chrome.users",
				Syntax:  "proto3",
				MessageType: []*chromepolicy.Proto2DescriptorProto{
					{
						Name: "RestrictSigninToPattern",
						Field: []*chromepolicy.Proto2FieldDescriptorProto{
							{Name: "restrictSigninToPattern", Type: "TYPE_STRING"},
						},
					},
				},
			},
		},
		"chrome.users.OnlineRevocationChecks": {
			Name:              "customers/" + testCustomerID + "/policySchemas/chrome.users.OnlineRevocationChecks",
			SchemaName:        "chrome.users.OnlineRevocationChecks",
			PolicyDescription: "Enables online revocation checks.",
			Definition: &chromepolicy.Proto2FileDescriptorProto{
				Name:    "online_revocation_checks.proto",
				Package: "chrome.users",
				Syntax:  "proto3",
				MessageType: []*chromepolicy.Proto2DescriptorProto{
					{
						Name: "OnlineRevocationChecks",
						Field: []*chromepolicy.Proto2FieldDescriptorProto{
							{Name: "enableOnlineRevocationChecks", Type: "TYPE_BOOL"},
						},
					},
				},
			},
		},
		"chrome.users.ManagedBookmarksSetting": {
			Name:              "customers/" + testCustomerID + "/policySchemas/chrome.users.ManagedBookmarksSetting",
			SchemaName:        "chrome.users.ManagedBookmarksSetting",
			PolicyDescription: "Configures managed bookmarks.",
			Definition: &chromepolicy.Proto2FileDescriptorProto{
				Name:    "managed_bookmarks.proto",
				Package: "chrome.users",
				Syntax:  "proto3",
				MessageType: []*chromepolicy.Proto2DescriptorProto{
					{
						Name: "ManagedBookmarksSetting",
						Field: []*chromepolicy.Proto2FieldDescriptorProto{
							{Name: "managedBookmarks", Type: "TYPE_MESSAGE"},
						},
					},
				},
			},
		},
		"chrome.users.ShowLogoutButton": {
			Name:              "customers/" + testCustomerID + "/policySchemas/chrome.users.ShowLogoutButton",
			SchemaName:        "chrome.users.ShowLogoutButton",
			PolicyDescription: "Shows the logout button in the tray.",
			Definition: &chromepolicy.Proto2FileDescriptorProto{
				Name:    "show_logout_button.proto",
				Package: "chrome.users",
				Syntax:  "proto3",
				MessageType: []*chromepolicy.Proto2DescriptorProto{
					{
						Name: "ShowLogoutButton",
						Field: []*chromepolicy.Proto2FieldDescriptorProto{
							{Name: "showLogoutButton", Type: "TYPE_BOOL"},
						},
					},
				},
			},
		},
	}
}

func newMockProviderFactories(srv *mockWorkspaceServer) map[string]func() (*schema.Provider, error) {
	return map[string]func() (*schema.Provider, error){
		"googleworkspace": func() (*schema.Provider, error) {
			return newWithTestTransport("dev", srv.transport())(), nil
		},
	}
}

func (s *mockWorkspaceServer) transport() http.RoundTripper {
	target, _ := url.Parse(s.server.URL)
	base := s.server.Client().Transport
	if base == nil {
		base = http.DefaultTransport
	}
	return roundTripFunc(func(req *http.Request) (*http.Response, error) {
		cloned := req.Clone(req.Context())
		cloned.URL.Scheme = target.Scheme
		cloned.URL.Host = target.Host
		cloned.Host = target.Host
		cloned.RequestURI = ""
		return base.RoundTrip(cloned)
	})
}

func (s *mockWorkspaceServer) nextEtagLocked() string {
	s.etagSeq++
	return fmt.Sprintf(`"etag-%d"`, s.etagSeq)
}

func (s *mockWorkspaceServer) nextIDLocked() int64 {
	s.idSeq++
	return s.idSeq
}

func (s *mockWorkspaceServer) setPageSize(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pageSize = n
}

func (s *mockWorkspaceServer) seedDomain(d *directory.Domains) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(d)
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.domains[cp.DomainName] = cp
}

func (s *mockWorkspaceServer) seedDomainAlias(da *directory.DomainAlias) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(da)
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.domainAliases[cp.DomainAliasName] = cp
}

func (s *mockWorkspaceServer) seedGroup(g *directory.Group) *directory.Group {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(g)
	if cp.Id == "" {
		cp.Id = fmt.Sprintf("grp-%d", s.nextIDLocked())
	}
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.groups[cp.Id] = cp
	if _, ok := s.groupMembers[cp.Id]; !ok {
		s.groupMembers[cp.Id] = map[string]*directory.Member{}
	}
	return cloneJSON(cp)
}

func (s *mockWorkspaceServer) seedGroupMember(groupID string, m *directory.Member) *directory.Member {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.findGroupLocked(groupID)
	key := groupID
	if g != nil {
		key = g.Id
	}
	if _, ok := s.groupMembers[key]; !ok {
		s.groupMembers[key] = map[string]*directory.Member{}
	}
	cp := cloneJSON(m)
	if cp.Id == "" {
		cp.Id = fmt.Sprintf("mbr-%d", s.nextIDLocked())
	}
	if cp.Status == "" {
		cp.Status = "ACTIVE"
	}
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.groupMembers[key][cp.Id] = cp
	return cloneJSON(cp)
}

func (s *mockWorkspaceServer) seedDerivedGroupMember(groupID string, m *directory.Member) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.findGroupLocked(groupID)
	key := groupID
	if g != nil {
		key = g.Id
	}
	cp := cloneJSON(m)
	if cp.Id == "" {
		cp.Id = fmt.Sprintf("dmbr-%d", s.nextIDLocked())
	}
	if cp.Status == "" {
		cp.Status = "ACTIVE"
	}
	s.groupDerivedMembers[key] = append(s.groupDerivedMembers[key], cp)
}

func defaultGroupSettings(email string) *groupssettings.Groups {
	return &groupssettings.Groups{
		Email:                                   email,
		WhoCanJoin:                              "CAN_REQUEST_TO_JOIN",
		WhoCanViewMembership:                    "ALL_MEMBERS_CAN_VIEW",
		WhoCanViewGroup:                         "ALL_MEMBERS_CAN_VIEW",
		AllowExternalMembers:                    "false",
		WhoCanPostMessage:                       "ALL_MEMBERS_CAN_POST",
		AllowWebPosting:                         "true",
		IsArchived:                              "false",
		ArchiveOnly:                             "false",
		MessageModerationLevel:                  "MODERATE_NONE",
		SpamModerationLevel:                     "MODERATE",
		ReplyTo:                                 "REPLY_TO_IGNORE",
		IncludeCustomFooter:                     "false",
		SendMessageDenyNotification:             "false",
		MembersCanPostAsTheGroup:                "false",
		IncludeInGlobalAddressList:              "true",
		WhoCanLeaveGroup:                        "ALL_MEMBERS_CAN_LEAVE",
		WhoCanContactOwner:                      "ALL_MANAGERS_CAN_CONTACT",
		WhoCanModerateMembers:                   "OWNERS_AND_MANAGERS",
		WhoCanModerateContent:                   "OWNERS_AND_MANAGERS",
		WhoCanAssistContent:                     "NONE",
		CustomRolesEnabledForSettingsToBeMerged: "false",
		EnableCollaborativeInbox:                "false",
		WhoCanDiscoverGroup:                     "ALL_IN_DOMAIN_CAN_DISCOVER",
	}
}

func (s *mockWorkspaceServer) seedGroupSettings(gs *groupssettings.Groups) {
	s.mu.Lock()
	defer s.mu.Unlock()
	base := defaultGroupSettings(gs.Email)
	data, _ := json.Marshal(gs)
	_ = json.Unmarshal(data, base)
	s.groupSettings[strings.ToLower(base.Email)] = &groupSettingsEntry{
		settings: base,
		etag:     s.nextEtagLocked(),
	}
}

func (s *mockWorkspaceServer) seedOrgUnit(ou *directory.OrgUnit) *directory.OrgUnit {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(ou)
	if cp.OrgUnitId == "" {
		cp.OrgUnitId = fmt.Sprintf("id:ou-%d", s.nextIDLocked())
	}
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	if cp.ParentOrgUnitPath == "" {
		cp.ParentOrgUnitPath = "/"
	}
	if cp.ParentOrgUnitId == "" {
		cp.ParentOrgUnitId = "id:root"
	}
	if cp.OrgUnitPath == "" {
		cp.OrgUnitPath = joinOrgUnitPath(cp.ParentOrgUnitPath, cp.Name)
	}
	s.orgUnits[cp.OrgUnitId] = cp
	return cloneJSON(cp)
}

func (s *mockWorkspaceServer) seedPrivileges(p *directory.Privileges) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(p)
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.privileges = cp
}

func (s *mockWorkspaceServer) seedRole(r *directory.Role) *directory.Role {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(r)
	if cp.RoleId == 0 {
		cp.RoleId = s.nextIDLocked()
	}
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.roles[strconv.FormatInt(cp.RoleId, 10)] = cp
	return cloneJSON(cp)
}

func (s *mockWorkspaceServer) seedSchema(sc *directory.Schema) *directory.Schema {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(sc)
	if cp.SchemaId == "" {
		cp.SchemaId = fmt.Sprintf("schema-%d", s.nextIDLocked())
	}
	if cp.DisplayName == "" {
		cp.DisplayName = cp.SchemaName
	}
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	s.normalizeSchemaFieldsLocked(cp)
	s.schemas[cp.SchemaId] = cp
	return cloneJSON(cp)
}

func (s *mockWorkspaceServer) seedUser(u *directory.User) *directory.User {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := cloneJSON(u)
	if cp.Id == "" {
		cp.Id = fmt.Sprintf("usr-%d", s.nextIDLocked())
	}
	if cp.CustomerId == "" {
		cp.CustomerId = testCustomerID
	}
	if cp.OrgUnitPath == "" {
		cp.OrgUnitPath = "/"
	}
	if cp.Etag == "" {
		cp.Etag = s.nextEtagLocked()
	}
	cp.Password = ""
	cp.HashFunction = ""
	if cp.Name != nil && cp.Name.FullName == "" {
		cp.Name.FullName = strings.TrimSpace(cp.Name.GivenName + " " + cp.Name.FamilyName)
	}
	s.users[cp.Id] = cp
	return cloneJSON(cp)
}

func (s *mockWorkspaceServer) hasChromePolicy(orgUnitID, schemaName string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	target := "orgunits/" + strings.TrimPrefix(orgUnitID, "id:")
	policies, ok := s.chromePolicies[target]
	if !ok {
		return false
	}
	_, exists := policies[schemaName]
	return exists
}

func (s *mockWorkspaceServer) deleteGroup(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.groups, id)
	delete(s.groupMembers, id)
	delete(s.groupDerivedMembers, id)
}

func (s *mockWorkspaceServer) groupMemberCount(groupID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := groupID
	if g := s.findGroupLocked(groupID); g != nil {
		key = g.Id
	}
	return len(s.groupMembers[key])
}

func (s *mockWorkspaceServer) checkDestroyed(state *terraform.State) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for name, rs := range state.RootModule().Resources {
		if rs.Primary == nil || strings.HasPrefix(name, "data.") {
			continue
		}
		switch rs.Type {
		case "googleworkspace_domain":
			if _, ok := s.domains[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_domain_alias":
			if _, ok := s.domainAliases[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_group":
			if _, ok := s.groups[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_group_member":
			groupID := rs.Primary.Attributes["group_id"]
			if g := s.findGroupLocked(groupID); g != nil {
				groupID = g.Id
			}
			email := rs.Primary.Attributes["email"]
			memberID := rs.Primary.Attributes["member_id"]
			for _, m := range s.groupMembers[groupID] {
				if (memberID != "" && m.Id == memberID) || (email != "" && strings.EqualFold(m.Email, email)) {
					return fmt.Errorf("%s (%s) still exists in group %s", name, rs.Primary.ID, groupID)
				}
			}
		case "googleworkspace_group_members":
			groupID := rs.Primary.Attributes["group_id"]
			if g := s.findGroupLocked(groupID); g != nil {
				groupID = g.Id
			}
			if len(s.groupMembers[groupID]) > 0 {
				return fmt.Errorf("%s (%s) still has %d members in mock server", name, rs.Primary.ID, len(s.groupMembers[groupID]))
			}
		case "googleworkspace_group_settings":
			// State-only delete in groupssettings/v1; parent group is checked above.
		case "googleworkspace_org_unit":
			if _, ok := s.orgUnits[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_role":
			if _, ok := s.roles[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_role_assignment":
			if _, ok := s.roleAssignments[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_schema":
			if _, ok := s.schemas[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_user":
			if _, ok := s.users[rs.Primary.ID]; ok {
				return fmt.Errorf("%s (%s) still exists in mock server", name, rs.Primary.ID)
			}
		case "googleworkspace_chrome_policy":
			target := "orgunits/" + strings.TrimPrefix(rs.Primary.Attributes["org_unit_id"], "id:")
			if len(s.chromePolicies[target]) > 0 {
				return fmt.Errorf("%s (%s) still has %d chrome policies in mock server", name, target, len(s.chromePolicies[target]))
			}
		case "googleworkspace_gmail_send_as_alias":
			primary := rs.Primary.Attributes["primary_email"]
			sendAs := rs.Primary.Attributes["send_as_email"]
			if _, ok := s.sendAsAliases[primary][sendAs]; ok {
				return fmt.Errorf("%s (%s/%s) still exists in mock server", name, primary, sendAs)
			}
		}
	}
	return nil
}

func (s *mockWorkspaceServer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	escapedPath := r.URL.EscapedPath()
	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case strings.HasPrefix(escapedPath, "/admin/directory/v1/"):
		s.serveDirectory(w, r, strings.TrimPrefix(escapedPath, "/admin/directory/v1/"))
	case strings.HasPrefix(escapedPath, "/groups/v1/groups/"):
		s.serveGroupsSettings(w, r, unescapeSegment(strings.TrimPrefix(escapedPath, "/groups/v1/groups/")))
	case strings.HasPrefix(escapedPath, "/v1/customers/"):
		s.serveChromePolicy(w, r, strings.TrimPrefix(escapedPath, "/v1/customers/"))
	case strings.HasPrefix(escapedPath, "/gmail/v1/users/"):
		s.serveGmail(w, r, strings.TrimPrefix(escapedPath, "/gmail/v1/users/"))
	default:
		writeGoogleError(w, http.StatusNotFound, "unhandled mock route: "+escapedPath)
	}
}

func (s *mockWorkspaceServer) serveDirectory(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.Split(rest, "/")

	// /customer/{customer}/...
	if len(parts) >= 3 && parts[0] == "customer" {
		customer := unescapeSegment(parts[1])
		resource := parts[2]
		tail := parts[3:]

		switch resource {
		case "domains":
			s.serveDomains(w, r, tail)
			return
		case "domainaliases":
			s.serveDomainAliases(w, r, tail)
			return
		case "orgunits":
			s.serveOrgUnits(w, r, customer, tail)
			return
		case "schemas":
			s.serveSchemas(w, r, tail)
			return
		case "roles":
			if len(tail) == 2 && tail[0] == "ALL" && tail[1] == "privileges" && r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, s.privileges)
				return
			}
			s.serveRoles(w, r, tail)
			return
		case "roleassignments":
			s.serveRoleAssignments(w, r, tail)
			return
		}
	}

	if len(parts) >= 1 && parts[0] == "groups" {
		s.serveGroups(w, r, parts[1:])
		return
	}

	if len(parts) >= 1 && parts[0] == "users" {
		s.serveUsers(w, r, parts[1:])
		return
	}

	writeGoogleError(w, http.StatusNotFound, "unhandled directory route: "+rest)
}

func (s *mockWorkspaceServer) serveDomains(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.Domains
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.Etag = s.nextEtagLocked()
		obj.Verified = true
		obj.CreationTime = 1700000000000
		s.domains[obj.DomainName] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		name := unescapeSegment(tail[0])
		dom, ok := s.domains[name]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "domain not found: "+name)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, dom.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, dom, dom.Etag)
		case http.MethodDelete:
			delete(s.domains, name)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid domains path")
	}
}

func (s *mockWorkspaceServer) serveDomainAliases(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.DomainAlias
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.Etag = s.nextEtagLocked()
		obj.Verified = true
		obj.CreationTime = 1700000000000
		s.domainAliases[obj.DomainAliasName] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		name := unescapeSegment(tail[0])
		da, ok := s.domainAliases[name]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "domain alias not found: "+name)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, da.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, da, da.Etag)
		case http.MethodDelete:
			delete(s.domainAliases, name)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid domain aliases path")
	}
}

func (s *mockWorkspaceServer) findGroupLocked(key string) *directory.Group {
	if g, ok := s.groups[key]; ok {
		return g
	}
	for _, g := range s.groups {
		if strings.EqualFold(g.Email, key) {
			return g
		}
		for _, a := range g.Aliases {
			if strings.EqualFold(a, key) {
				return g
			}
		}
	}
	return nil
}

func (s *mockWorkspaceServer) serveGroups(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodGet:
		ids := sortedKeys(s.groups)
		page, next := paginate(ids, r.URL.Query().Get("pageToken"), s.pageSize)
		resp := &directory.Groups{NextPageToken: next}
		for _, id := range page {
			resp.Groups = append(resp.Groups, s.groups[id])
		}
		writeJSON(w, http.StatusOK, resp)
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.Group
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.Id = fmt.Sprintf("grp-%d", s.nextIDLocked())
		obj.Etag = s.nextEtagLocked()
		obj.AdminCreated = true
		s.groups[obj.Id] = cloneJSON(&obj)
		s.groupMembers[obj.Id] = map[string]*directory.Member{}
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		key := unescapeSegment(tail[0])
		g := s.findGroupLocked(key)
		if g == nil {
			writeGoogleError(w, http.StatusNotFound, "group not found: "+key)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, g.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, g, g.Etag)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(g)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.Id = g.Id
			cp.Etag = s.nextEtagLocked()
			s.groups[g.Id] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(s.groups, g.Id)
			delete(s.groupMembers, g.Id)
			delete(s.groupDerivedMembers, g.Id)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	case len(tail) >= 2 && tail[1] == "aliases":
		g := s.findGroupLocked(unescapeSegment(tail[0]))
		if g == nil {
			writeGoogleError(w, http.StatusNotFound, "group not found")
			return
		}
		if len(tail) == 2 && r.Method == http.MethodPost {
			var a directory.Alias
			if err := readJSON(r, &a); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			if !containsString(g.Aliases, a.Alias) {
				g.Aliases = append(g.Aliases, a.Alias)
			}
			g.Etag = s.nextEtagLocked()
			writeJSON(w, http.StatusOK, &a)
			return
		}
		if len(tail) == 3 && r.Method == http.MethodDelete {
			alias := unescapeSegment(tail[2])
			g.Aliases = removeString(g.Aliases, alias)
			g.Etag = s.nextEtagLocked()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeGoogleError(w, http.StatusNotFound, "invalid group aliases path")
	case len(tail) >= 2 && tail[1] == "members":
		s.serveGroupMembers(w, r, unescapeSegment(tail[0]), tail[2:])
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid groups path")
	}
}

func (s *mockWorkspaceServer) findMemberLocked(groupID, memberKey string) *directory.Member {
	members := s.groupMembers[groupID]
	if m, ok := members[memberKey]; ok {
		return m
	}
	for _, m := range members {
		if strings.EqualFold(m.Email, memberKey) {
			return m
		}
	}
	return nil
}

func (s *mockWorkspaceServer) serveGroupMembers(w http.ResponseWriter, r *http.Request, groupKey string, tail []string) {
	g := s.findGroupLocked(groupKey)
	if g == nil {
		writeGoogleError(w, http.StatusNotFound, "group not found: "+groupKey)
		return
	}
	if _, ok := s.groupMembers[g.Id]; !ok {
		s.groupMembers[g.Id] = map[string]*directory.Member{}
	}
	members := s.groupMembers[g.Id]

	switch {
	case len(tail) == 0 && r.Method == http.MethodGet:
		var all []*directory.Member
		for _, id := range sortedKeys(members) {
			all = append(all, members[id])
		}
		if r.URL.Query().Get("includeDerivedMembership") == "true" {
			all = append(all, s.groupDerivedMembers[g.Id]...)
		}
		pageItems, next := paginateSlice(all, r.URL.Query().Get("pageToken"), s.pageSize)
		writeJSON(w, http.StatusOK, &directory.Members{
			Members:       pageItems,
			NextPageToken: next,
		})
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.Member
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.Id = fmt.Sprintf("mbr-%d", s.nextIDLocked())
		obj.Status = "ACTIVE"
		obj.Etag = s.nextEtagLocked()
		members[obj.Id] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		memberKey := unescapeSegment(tail[0])
		m := s.findMemberLocked(g.Id, memberKey)
		if m == nil {
			writeGoogleError(w, http.StatusNotFound, "member not found: "+memberKey)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, m.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, m, m.Etag)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(m)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.Id = m.Id
			cp.Etag = s.nextEtagLocked()
			members[m.Id] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(members, m.Id)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid members path")
	}
}

func (s *mockWorkspaceServer) findOrgUnitLocked(key string) *directory.OrgUnit {
	if ou, ok := s.orgUnits[key]; ok {
		return ou
	}
	norm := "/" + strings.TrimPrefix(key, "/")
	for _, ou := range s.orgUnits {
		if ou.OrgUnitPath == key || ou.OrgUnitPath == norm {
			return ou
		}
	}
	return nil
}

func (s *mockWorkspaceServer) serveOrgUnits(w http.ResponseWriter, r *http.Request, customer string, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.OrgUnit
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.OrgUnitId = fmt.Sprintf("id:ou-%d", s.nextIDLocked())
		obj.Etag = s.nextEtagLocked()
		if obj.ParentOrgUnitPath == "" {
			if obj.ParentOrgUnitId != "" {
				if parent := s.findOrgUnitLocked(obj.ParentOrgUnitId); parent != nil {
					obj.ParentOrgUnitPath = parent.OrgUnitPath
				} else {
					obj.ParentOrgUnitPath = "/"
				}
			} else {
				obj.ParentOrgUnitPath = "/"
			}
		}
		if obj.ParentOrgUnitId == "" {
			if parent := s.findOrgUnitLocked(obj.ParentOrgUnitPath); parent != nil {
				obj.ParentOrgUnitId = parent.OrgUnitId
			} else {
				obj.ParentOrgUnitId = "id:root"
			}
		}
		obj.OrgUnitPath = joinOrgUnitPath(obj.ParentOrgUnitPath, obj.Name)
		s.orgUnits[obj.OrgUnitId] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) >= 1:
		var rawParts []string
		for _, p := range tail {
			rawParts = append(rawParts, unescapeSegment(p))
		}
		key := strings.Join(rawParts, "/")
		ou := s.findOrgUnitLocked(key)
		if ou == nil {
			writeGoogleError(w, http.StatusNotFound, "orgunit not found for "+customer+": "+key)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, ou.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, ou, ou.Etag)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(ou)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.OrgUnitId = ou.OrgUnitId
			cp.OrgUnitPath = joinOrgUnitPath(cp.ParentOrgUnitPath, cp.Name)
			cp.Etag = s.nextEtagLocked()
			s.orgUnits[ou.OrgUnitId] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(s.orgUnits, ou.OrgUnitId)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid orgunits path")
	}
}

func (s *mockWorkspaceServer) serveRoles(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodGet:
		ids := sortedKeys(s.roles)
		page, next := paginate(ids, r.URL.Query().Get("pageToken"), s.pageSize)
		resp := &directory.Roles{NextPageToken: next}
		for _, id := range page {
			resp.Items = append(resp.Items, s.roles[id])
		}
		writeJSON(w, http.StatusOK, resp)
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.Role
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.RoleId = s.nextIDLocked()
		obj.Etag = s.nextEtagLocked()
		s.roles[strconv.FormatInt(obj.RoleId, 10)] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		id := unescapeSegment(tail[0])
		role, ok := s.roles[id]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "role not found: "+id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, role.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, role, role.Etag)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(role)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.RoleId = role.RoleId
			cp.Etag = s.nextEtagLocked()
			s.roles[id] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(s.roles, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid roles path")
	}
}

func (s *mockWorkspaceServer) serveRoleAssignments(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.RoleAssignment
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.RoleAssignmentId = s.nextIDLocked()
		obj.Etag = s.nextEtagLocked()
		s.roleAssignments[strconv.FormatInt(obj.RoleAssignmentId, 10)] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		id := unescapeSegment(tail[0])
		ra, ok := s.roleAssignments[id]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "role assignment not found: "+id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, ra.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, ra, ra.Etag)
		case http.MethodDelete:
			delete(s.roleAssignments, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid roleassignments path")
	}
}

func (s *mockWorkspaceServer) findSchemaLocked(key string) *directory.Schema {
	if sc, ok := s.schemas[key]; ok {
		return sc
	}
	for _, sc := range s.schemas {
		if sc.SchemaName == key {
			return sc
		}
	}
	return nil
}

func (s *mockWorkspaceServer) normalizeSchemaFieldsLocked(sc *directory.Schema) {
	for _, f := range sc.Fields {
		if f.FieldId == "" {
			f.FieldId = fmt.Sprintf("fld-%d", s.nextIDLocked())
		}
		if f.Etag == "" {
			f.Etag = s.nextEtagLocked()
		}
		if f.DisplayName == "" {
			f.DisplayName = f.FieldName
		}
		if f.NumericIndexingSpec != nil && f.NumericIndexingSpec.MinValue == 0 && f.NumericIndexingSpec.MaxValue == 0 {
			f.NumericIndexingSpec = nil
		}
	}
}

func (s *mockWorkspaceServer) serveSchemas(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.Schema
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.SchemaId = fmt.Sprintf("schema-%d", s.nextIDLocked())
		if obj.DisplayName == "" {
			obj.DisplayName = obj.SchemaName
		}
		obj.Etag = s.nextEtagLocked()
		s.normalizeSchemaFieldsLocked(&obj)
		s.schemas[obj.SchemaId] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		key := unescapeSegment(tail[0])
		sc := s.findSchemaLocked(key)
		if sc == nil {
			writeGoogleError(w, http.StatusNotFound, "schema not found: "+key)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, sc.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, sc, sc.Etag)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(sc)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.SchemaId = sc.SchemaId
			cp.Etag = s.nextEtagLocked()
			s.normalizeSchemaFieldsLocked(cp)
			s.schemas[sc.SchemaId] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(s.schemas, sc.SchemaId)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid schemas path")
	}
}

func (s *mockWorkspaceServer) findUserLocked(key string) *directory.User {
	if u, ok := s.users[key]; ok {
		return u
	}
	for _, u := range s.users {
		if strings.EqualFold(u.PrimaryEmail, key) {
			return u
		}
	}
	return nil
}

func (s *mockWorkspaceServer) serveUsers(w http.ResponseWriter, r *http.Request, tail []string) {
	switch {
	case len(tail) == 0 && r.Method == http.MethodGet:
		ids := sortedKeys(s.users)
		page, next := paginate(ids, r.URL.Query().Get("pageToken"), s.pageSize)
		resp := &directory.Users{NextPageToken: next}
		for _, id := range page {
			resp.Users = append(resp.Users, s.users[id])
		}
		writeJSON(w, http.StatusOK, resp)
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj directory.User
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		obj.Id = fmt.Sprintf("usr-%d", s.nextIDLocked())
		obj.CustomerId = testCustomerID
		obj.Etag = s.nextEtagLocked()
		obj.Password = ""
		obj.HashFunction = ""
		if obj.OrgUnitPath == "" {
			obj.OrgUnitPath = "/"
		}
		if obj.Name != nil && obj.Name.FullName == "" {
			obj.Name.FullName = strings.TrimSpace(obj.Name.GivenName + " " + obj.Name.FamilyName)
		}
		s.users[obj.Id] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		key := unescapeSegment(tail[0])
		u := s.findUserLocked(key)
		if u == nil {
			writeGoogleError(w, http.StatusNotFound, "user not found: "+key)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if checkNotModified(w, r, u.Etag) {
				return
			}
			writeJSONWithEtag(w, http.StatusOK, u, u.Etag)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(u)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.Id = u.Id
			cp.Password = ""
			cp.HashFunction = ""
			if cp.Name != nil && (cp.Name.GivenName != "" || cp.Name.FamilyName != "") {
				cp.Name.FullName = strings.TrimSpace(cp.Name.GivenName + " " + cp.Name.FamilyName)
			}
			cp.Etag = s.nextEtagLocked()
			s.users[u.Id] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(s.users, u.Id)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	case len(tail) >= 2 && tail[1] == "aliases":
		u := s.findUserLocked(unescapeSegment(tail[0]))
		if u == nil {
			writeGoogleError(w, http.StatusNotFound, "user not found")
			return
		}
		if len(tail) == 2 && r.Method == http.MethodPost {
			var a directory.Alias
			if err := readJSON(r, &a); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			if !containsString(u.Aliases, a.Alias) {
				u.Aliases = append(u.Aliases, a.Alias)
			}
			u.Etag = s.nextEtagLocked()
			writeJSON(w, http.StatusOK, &a)
			return
		}
		if len(tail) == 3 && r.Method == http.MethodDelete {
			alias := unescapeSegment(tail[2])
			u.Aliases = removeString(u.Aliases, alias)
			u.Etag = s.nextEtagLocked()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeGoogleError(w, http.StatusNotFound, "invalid user aliases path")
	case len(tail) == 2 && tail[1] == "makeAdmin" && r.Method == http.MethodPost:
		u := s.findUserLocked(unescapeSegment(tail[0]))
		if u == nil {
			writeGoogleError(w, http.StatusNotFound, "user not found")
			return
		}
		var req directory.UserMakeAdmin
		if err := readJSON(r, &req); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		u.IsAdmin = req.Status
		u.Etag = s.nextEtagLocked()
		w.WriteHeader(http.StatusNoContent)
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid users path")
	}
}

func (s *mockWorkspaceServer) serveGroupsSettings(w http.ResponseWriter, r *http.Request, email string) {
	key := strings.ToLower(email)
	switch r.Method {
	case http.MethodGet:
		entry, ok := s.groupSettings[key]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "group settings not found: "+email)
			return
		}
		if checkNotModified(w, r, entry.etag) {
			return
		}
		writeJSONWithEtag(w, http.StatusOK, entry.settings, entry.etag)
	case http.MethodPut, http.MethodPatch:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		entry, ok := s.groupSettings[key]
		var base *groupssettings.Groups
		if ok {
			base = cloneJSON(entry.settings)
		} else {
			base = defaultGroupSettings(email)
		}
		if err := json.Unmarshal(body, base); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		base.Email = email
		etag := s.nextEtagLocked()
		s.groupSettings[key] = &groupSettingsEntry{settings: base, etag: etag}
		writeJSONWithEtag(w, http.StatusOK, base, etag)
	default:
		writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
	}
}

func (s *mockWorkspaceServer) serveChromePolicy(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		writeGoogleError(w, http.StatusNotFound, "invalid chrome policy path: "+rest)
		return
	}
	sub := parts[1]

	switch {
	case strings.HasPrefix(sub, "policySchemas/") && r.Method == http.MethodGet:
		schemaName := unescapeSegment(strings.TrimPrefix(sub, "policySchemas/"))
		sc, ok := s.policySchemas[schemaName]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "policy schema not found: "+schemaName)
			return
		}
		writeJSON(w, http.StatusOK, sc)
	case sub == "policies/orgunits:batchModify" && r.Method == http.MethodPost:
		var req chromepolicy.GoogleChromePolicyVersionsV1BatchModifyOrgUnitPoliciesRequest
		if err := readJSON(r, &req); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		for _, item := range req.Requests {
			target := item.PolicyTargetKey.TargetResource
			if _, ok := s.chromePolicies[target]; !ok {
				s.chromePolicies[target] = map[string]*chromepolicy.GoogleChromePolicyVersionsV1PolicyValue{}
			}
			s.chromePolicies[target][item.PolicyValue.PolicySchema] = cloneJSON(item.PolicyValue)
		}
		writeJSON(w, http.StatusOK, &chromepolicy.GoogleProtobufEmpty{})
	case sub == "policies/orgunits:batchInherit" && r.Method == http.MethodPost:
		var req chromepolicy.GoogleChromePolicyVersionsV1BatchInheritOrgUnitPoliciesRequest
		if err := readJSON(r, &req); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		for _, item := range req.Requests {
			target := item.PolicyTargetKey.TargetResource
			if policies, ok := s.chromePolicies[target]; ok {
				delete(policies, item.PolicySchema)
			}
		}
		writeJSON(w, http.StatusOK, &chromepolicy.GoogleProtobufEmpty{})
	case sub == "policies:resolve" && r.Method == http.MethodPost:
		var req chromepolicy.GoogleChromePolicyVersionsV1ResolveRequest
		if err := readJSON(r, &req); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		resp := &chromepolicy.GoogleChromePolicyVersionsV1ResolveResponse{}
		if policies, ok := s.chromePolicies[req.PolicyTargetKey.TargetResource]; ok {
			if val, exists := policies[req.PolicySchemaFilter]; exists {
				resp.ResolvedPolicies = append(resp.ResolvedPolicies, &chromepolicy.GoogleChromePolicyVersionsV1ResolvedPolicy{
					TargetKey: cloneJSON(req.PolicyTargetKey),
					Value:     cloneJSON(val),
				})
			}
		}
		writeJSON(w, http.StatusOK, resp)
	default:
		writeGoogleError(w, http.StatusNotFound, "unhandled chrome policy path: "+sub)
	}
}

func (s *mockWorkspaceServer) serveGmail(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.Split(rest, "/")
	if len(parts) < 3 || parts[1] != "settings" || parts[2] != "sendAs" {
		writeGoogleError(w, http.StatusNotFound, "unhandled gmail path: "+rest)
		return
	}
	userID := unescapeSegment(parts[0])
	tail := parts[3:]
	if _, ok := s.sendAsAliases[userID]; !ok {
		s.sendAsAliases[userID] = map[string]*gmail.SendAs{}
	}
	aliases := s.sendAsAliases[userID]

	switch {
	case len(tail) == 0 && r.Method == http.MethodPost:
		var obj gmail.SendAs
		if err := readJSON(r, &obj); err != nil {
			writeGoogleError(w, http.StatusBadRequest, err.Error())
			return
		}
		if obj.VerificationStatus == "" {
			obj.VerificationStatus = "accepted"
		}
		stripSendAsSecrets(&obj)
		aliases[obj.SendAsEmail] = cloneJSON(&obj)
		writeJSON(w, http.StatusOK, &obj)
	case len(tail) == 1:
		email := unescapeSegment(tail[0])
		existing, ok := aliases[email]
		if !ok {
			writeGoogleError(w, http.StatusNotFound, "sendAs alias not found: "+email)
			return
		}
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, existing)
		case http.MethodPut, http.MethodPatch:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp := cloneJSON(existing)
			if err := json.Unmarshal(body, cp); err != nil {
				writeGoogleError(w, http.StatusBadRequest, err.Error())
				return
			}
			cp.SendAsEmail = existing.SendAsEmail
			stripSendAsSecrets(cp)
			aliases[email] = cp
			writeJSON(w, http.StatusOK, cp)
		case http.MethodDelete:
			delete(aliases, email)
			w.WriteHeader(http.StatusNoContent)
		default:
			writeGoogleError(w, http.StatusMethodNotAllowed, r.Method)
		}
	default:
		writeGoogleError(w, http.StatusNotFound, "invalid gmail sendAs path")
	}
}

func stripSendAsSecrets(sa *gmail.SendAs) {
	if sa.SmtpMsa != nil {
		sa.SmtpMsa.Username = ""
		sa.SmtpMsa.Password = ""
	}
}

func checkNotModified(w http.ResponseWriter, r *http.Request, etag string) bool {
	if inm := r.Header.Get("If-None-Match"); inm != "" && inm == etag {
		w.Header().Set("ETag", etag)
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	return false
}

func writeJSONWithEtag(w http.ResponseWriter, status int, v interface{}, etag string) {
	if etag != "" {
		w.Header().Set("ETag", etag)
	}
	writeJSON(w, status, v)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeGoogleError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]interface{}{
			"code":    status,
			"message": msg,
		},
	})
}

func readJSON(r *http.Request, dst interface{}) error {
	defer func() { _ = r.Body.Close() }()
	return json.NewDecoder(r.Body).Decode(dst)
}

func cloneJSON[T any](src *T) *T {
	data, _ := json.Marshal(src)
	var dst T
	_ = json.Unmarshal(data, &dst)
	return &dst
}

func unescapeSegment(s string) string {
	out, err := url.PathUnescape(s)
	if err != nil {
		return s
	}
	return out
}

func joinOrgUnitPath(parent, name string) string {
	parent = "/" + strings.Trim(parent, "/")
	name = strings.Trim(name, "/")
	if parent == "/" {
		return "/" + name
	}
	return parent + "/" + name
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func paginate(items []string, token string, pageSize int) ([]string, string) {
	return paginateSlice(items, token, pageSize)
}

func paginateSlice[T any](items []T, token string, pageSize int) ([]T, string) {
	start := 0
	if token != "" {
		if n, err := strconv.Atoi(token); err == nil && n >= 0 {
			start = n
		}
	}
	if start >= len(items) {
		return nil, ""
	}
	if pageSize <= 0 || start+pageSize >= len(items) {
		return items[start:], ""
	}
	end := start + pageSize
	return items[start:end], strconv.Itoa(end)
}

func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func removeString(slice []string, target string) []string {
	var out []string
	for _, s := range slice {
		if s != target {
			out = append(out, s)
		}
	}
	return out
}
