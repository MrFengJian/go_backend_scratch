package errs

import "errors"

const (
	FailedBindAuthorizationHeader   = "failed to bind Authorization header in request"
	NoAuthorizationHeaderError      = "No Authorization header in request"
	TokenIsNotEffective             = "token is expired or not valid"
	FailedToGenerateSnowFlakeId     = "failed to generate id by snowflake"
	FailedToGenerateToken           = "failed to generate token by jwt"
	InvalidAuthorizationHeaderError = "invalid Authorization header in request"

	NoUserToAuthenticate = "no user to check permission"
	InValidContextUser   = "invalid context user"
)

var (
	InvalidTokenError     = errors.New("token is invalid")
	MalformedTokenError   = errors.New("token is malformed")
	NotValidYetTokenError = errors.New("token is not active yet")
	IssuerNotMatchError   = errors.New("issuer is not matched")
	TokenExpiredError     = errors.New("token is expired")
)
