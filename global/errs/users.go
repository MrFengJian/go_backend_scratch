package errs

const (
	FailedLoginCode       = 10000
	IdParamNotFoundCode   = 10001
	UserNotFoundCode      = 10002
	InvalidLoginBodyCode  = 10003
	FailedGetUserCode     = 10004
	PassNotMatchCode      = 10005
	FailedToListUsersCode = 10006
	QueryParamInvalidCode = 10007
)

const (
	InvalidRequestBody = "invalid request body"
	UserNotFound       = "user is not found"
	PassNotMatch       = "password is not matched"
	FailedToListUsers  = "failed to list users"
)
