package authapi

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/registration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/go-ldap/ldap/v3"
	"go.uber.org/zap"
)

// validateNewAccount validates a new account, which has no password when magic link login is required.
// Password login rejects an empty password, so such an account can't be logged into with one.
func (s *Service) validateNewAccount(name string, email string, pwd1 string, pwd2 string) (userName string, userEmail string, password string, validateErr error) {
	if s.Config.MagicLinkRequired {
		userName, userEmail, validateErr = registration.ValidateAccount(name, email)
		return userName, userEmail, "", validateErr
	}

	return registration.ValidateAccountWithPasswords(name, email, pwd1, pwd2)
}

// Authenticate using LDAP and if user does not exist, automatically add user as a verified user
func (s *Service) authAndCreateUserLdap(ctx context.Context, userName string, userPassword string) (*thunderdome.User, string, error) {
	var authedUser *thunderdome.User
	var sessionID string
	var sessErr error

	l, err := ldap.DialURL(s.Config.AuthLdapUrl)
	if err != nil {
		s.Logger.Ctx(ctx).Error("Failed connecting to ldap server at " + s.Config.AuthLdapUrl)
		return authedUser, sessionID, err
	}
	defer l.Close()
	if s.Config.AuthLdapUseTls {
		err = l.StartTLS(&tls.Config{InsecureSkipVerify: true})
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed securing ldap connection", zap.Error(err))
			return authedUser, sessionID, err
		}
	}

	if s.Config.AuthLdapBindname != "" {
		err = l.Bind(s.Config.AuthLdapBindname, s.Config.AuthLdapBindpass)
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed binding for authentication", zap.Error(err))
			return authedUser, sessionID, err
		}
	}

	searchRequest := ldap.NewSearchRequest(s.Config.AuthLdapBasedn,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		fmt.Sprintf(s.Config.AuthLdapFilter, ldap.EscapeFilter(userName)),
		[]string{"dn", s.Config.AuthLdapMailAttr, s.Config.AuthLdapCnAttr},
		nil,
	)

	sr, err := l.Search(searchRequest)
	if err != nil {
		s.Logger.Ctx(ctx).Error("Failed performing ldap search query", zap.String("username", web.SanitizeForLogs(userName)), zap.Error(err))
		return authedUser, sessionID, err
	}

	if len(sr.Entries) != 1 {
		s.Logger.Ctx(ctx).Error("User does not exist or too many entries returned", zap.String("username", web.SanitizeForLogs(userName)))
		return authedUser, sessionID, errors.New("user not found")
	}

	userdn := sr.Entries[0].DN
	useremail := sr.Entries[0].GetAttributeValue(s.Config.AuthLdapMailAttr)
	usercn := sr.Entries[0].GetAttributeValue(s.Config.AuthLdapCnAttr)

	err = l.Bind(userdn, userPassword)
	if err != nil {
		s.Logger.Ctx(ctx).Error("Failed authenticating user", zap.String("username", web.SanitizeForLogs(userName)))
		return authedUser, sessionID, err
	}

	authedUser, err = s.UserDataSvc.GetUserByEmail(ctx, useremail)

	if authedUser == nil {
		var verifyID string
		s.Logger.Ctx(ctx).Error("User does not exist in database, auto-recruit", zap.String("useremail", web.SanitizeForLogs(useremail)))
		authedUser, verifyID, err = s.UserDataSvc.CreateUserRegistered(ctx, usercn, useremail, "", "")
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed auto-creating new user", zap.Error(err))
			return authedUser, sessionID, err
		}
		err = s.AuthDataSvc.VerifyUserAccount(ctx, verifyID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed verifying new user", zap.Error(err))
			return authedUser, sessionID, err
		}
		authedUser.Verified = true
		sessionID, err = s.AuthDataSvc.CreateSession(ctx, authedUser.ID, true)
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed creating user session", zap.Error(err))
			return authedUser, sessionID, err
		}
	} else {
		if authedUser.Disabled {
			return nil, "", fmt.Errorf("user is disabled")
		}

		sessionID, sessErr = s.AuthDataSvc.CreateSession(ctx, authedUser.ID, true)
		if sessErr != nil {
			s.Logger.Ctx(ctx).Error("Failed creating user session", zap.Error(err))
			return nil, "", err
		}
	}

	return authedUser, sessionID, nil
}

// Authenticate using HTTP headers and if user does not exist, automatically add user as a verified user
func (s *Service) authAndCreateUserHeader(ctx context.Context, username string, useremail string) (*thunderdome.User, string, error) {
	var authedUser *thunderdome.User
	var sessionId string
	var sessErr error

	authedUser, err := s.UserDataSvc.GetUserByEmail(ctx, useremail)

	if authedUser == nil {
		s.Logger.Ctx(ctx).Error("User does not exist in database, auto-recruit", zap.String("useremail", web.SanitizeForLogs(useremail)))
		var verifyID string
		authedUser, verifyID, err = s.UserDataSvc.CreateUserRegistered(ctx, username, useremail, "", "")
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed auto-creating new user", zap.Error(err))
			return authedUser, sessionId, err
		}
		err = s.AuthDataSvc.VerifyUserAccount(ctx, verifyID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed verifying new user", zap.Error(err))
			return authedUser, sessionId, err
		}
		authedUser.Verified = true
		sessionId, err = s.AuthDataSvc.CreateSession(ctx, authedUser.ID, true)
		if err != nil {
			s.Logger.Ctx(ctx).Error("Failed creating user session", zap.Error(err))
			return authedUser, sessionId, err
		}
	} else {
		if authedUser.Disabled {
			return nil, "", fmt.Errorf("user is disabled")
		}

		sessionId, sessErr = s.AuthDataSvc.CreateSession(ctx, authedUser.ID, true)
		if sessErr != nil {
			s.Logger.Ctx(ctx).Error("Failed creating user session", zap.Error(err))
			return nil, "", err
		}
	}

	return authedUser, sessionId, nil
}
