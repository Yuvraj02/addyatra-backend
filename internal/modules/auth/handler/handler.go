package handler

import (
	"encoding/json"
	"net/http"

	"github.com/addyatra/backend/internal/modules/auth/service"
	"github.com/addyatra/backend/internal/transport/http/response"
	"github.com/addyatra/backend/pkg/errorsx"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

type customerRegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type driverRegisterRequest struct {
	Email     string `json:"email"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	LicenseNo string `json:"license_no"`
	Password  string `json:"password"`
}

type ownerRegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) RegisterCustomer(w http.ResponseWriter, r *http.Request) {
	var req customerRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errorsx.ErrInvalidArgument)
		return
	}
	// Role from body is intentionally ignored — always CUSTOMER.
	result, err := h.svc.RegisterCustomer(r.Context(), service.RegisterCustomerInput{
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
		Phone:    req.Phone,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, result)
}

func (h *Handler) RegisterDriver(w http.ResponseWriter, r *http.Request) {
	var req driverRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errorsx.ErrInvalidArgument)
		return
	}
	result, err := h.svc.RegisterDriver(r.Context(), service.RegisterDriverInput{
		Email:     req.Email,
		FullName:  req.FullName,
		Phone:     req.Phone,
		LicenseNo: req.LicenseNo,
		Password:  req.Password,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, result)
}

func (h *Handler) RegisterOwner(w http.ResponseWriter, r *http.Request) {
	var req ownerRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errorsx.ErrInvalidArgument)
		return
	}
	result, err := h.svc.RegisterOwner(r.Context(), service.RegisterOwnerInput{
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
		Phone:    req.Phone,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, result)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, errorsx.ErrInvalidArgument)
		return
	}
	result, err := h.svc.Login(r.Context(), service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, result)
}
