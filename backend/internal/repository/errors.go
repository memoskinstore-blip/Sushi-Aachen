package repository

import "errors"

// User errors
var ErrEmailExists = errors.New("email already registered")
var ErrUserNotFound = errors.New("user not found")
var ErrInvalidCredentials = errors.New("invalid credentials")

// Admin errors
var ErrUsernameExists = errors.New("username already exists")
var ErrAdminNotFound = errors.New("admin not found")
var ErrInvalidAdminCredentials = errors.New("invalid admin credentials")

// Coupon errors
var ErrCouponCodeExists = errors.New("coupon code already exists")
var ErrCouponNotFound = errors.New("coupon not found")
var ErrCouponInactive = errors.New("coupon is inactive")
var ErrCouponNotYetValid = errors.New("coupon is not yet valid")
var ErrCouponExpired = errors.New("coupon has expired")
var ErrCouponUsageLimit = errors.New("coupon usage limit reached")
var ErrCouponAlreadyUsed = errors.New("you have already used this coupon")
var ErrCouponMinAmount = errors.New("minimum order amount not met")
var ErrCouponInvalid = errors.New("invalid coupon")

// Group buy errors
var ErrGroupBuyNotFound = errors.New("group buy not found")
var ErrGroupBuyFull = errors.New("group buy is full")
var ErrGroupBuyAlreadyJoined = errors.New("you have already joined this group buy")
var ErrGroupBuyExpired = errors.New("group buy has expired")
var ErrGroupBuyNotActive = errors.New("group buy is not active")
var ErrParticipantNotFound = errors.New("participant not found")

// Push errors
var ErrSubscriptionNotFound = errors.New("subscription not found")
var ErrPushConfigNotFound = errors.New("push configuration not found")