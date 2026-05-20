package constant

import "net/http"

const RequestIDKey = "API_CALL_ID"

type ResponseMap struct {
	Code    int
	Status  string
	Message string
}

const (
	ResponseStatusUnauthorized = "UNAUTHORIZED"
	ResponseStatusSuccess      = "SUCCESS"
	ResponseStatusFailed       = "FAILED"
	ResponseStatusBlocked      = "BLOCKED"
	ResponseStatusRejected     = "REJECTED"
	ResponseStatusBadRequest   = "BAD_REQUEST"
)

var (
	Res200Success             = ResponseMap{Code: http.StatusOK, Status: ResponseStatusSuccess, Message: "Success"}
	Res200Update              = ResponseMap{Code: http.StatusOK, Status: ResponseStatusSuccess, Message: "Success update data"}
	Res200Get                 = ResponseMap{Code: http.StatusOK, Status: ResponseStatusSuccess, Message: "Success get data"}
	Res200Delete              = ResponseMap{Code: http.StatusOK, Status: ResponseStatusSuccess, Message: "Success delete data"}
	Res201Create              = ResponseMap{Code: http.StatusCreated, Status: ResponseStatusSuccess, Message: "Success create data"}
	Res400InvalidPayload      = ResponseMap{Code: http.StatusBadRequest, Status: ResponseStatusBadRequest, Message: "Invalid payload data"}
	Res401Unauthorized        = ResponseMap{Code: http.StatusUnauthorized, Status: ResponseStatusUnauthorized, Message: "Unauthorized"}
	Res404NotFound            = ResponseMap{Code: http.StatusNotFound, Status: ResponseStatusBadRequest, Message: "Data not found"}
	Res409Rejected            = ResponseMap{Code: http.StatusConflict, Status: ResponseStatusRejected, Message: "Rejected conflict data"}
	Res422UnprocessableEntity = ResponseMap{Code: http.StatusUnprocessableEntity, Status: ResponseStatusFailed, Message: "Unprocessable entity"}
)
