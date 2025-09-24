package handler

import (
	services "CrocsClub/pkg/usecase/interfaces"
	"CrocsClub/pkg/utils/response"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	usecase services.PaymentUseCase
}

func NewPaymentHandler(use services.PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{
		usecase: use,
	}
}

func (p *PaymentHandler) MakePaymentRazorPay(c *gin.Context) {
	fmt.Println("=== MakePaymentRazorPay Handler Called ===")

	orderID := c.Query("order_id")
	userID := c.Query("user_id")
	fmt.Printf("Query params - order_id: %s, user_id: %s\n", orderID, userID)

	if orderID == "" || userID == "" {
		fmt.Println("Missing query parameters")
		errorRes := response.ClientResponse(http.StatusBadRequest, "order_id and user_id are required", nil, "missing query params")
		c.JSON(http.StatusBadRequest, errorRes)
		return
	}

	usrid, err := strconv.Atoi(userID)
	if err != nil {
		fmt.Printf("Invalid user_id: %s\n", userID)
		errorRes := response.ClientResponse(http.StatusBadRequest, "invalid user_id", nil, err.Error())
		c.JSON(http.StatusBadRequest, errorRes)
		return
	}

	fmt.Printf("Calling usecase with orderID: %s, userID: %d\n", orderID, usrid)
	orderItems, err := p.usecase.MakePaymentRazorPay(orderID, usrid)
	if err != nil {
		fmt.Printf("Usecase error: %v\n", err)
		errorRes := response.ClientResponse(http.StatusInternalServerError, "could not generate order details", nil, err.Error())
		c.JSON(http.StatusInternalServerError, errorRes)
		return
	}

	// Ensure Total is in paise (fallback if use case doesn't set it)
	if orderItems.Total == 0 && orderItems.FinalPrice > 0 {
		totalInPaise := int(orderItems.FinalPrice * 100) // Convert to int for paise
		orderItems.Total = totalInPaise
		fmt.Printf("Calculated Total (in paise): %d\n", totalInPaise)
	}

	// Ensure RazorpayKey is set (fallback, ideally set in use case)
	if orderItems.RazorpayKey == "" {
		orderItems.RazorpayKey = "rzp_test_R9XISvBDIptPnR"
		fmt.Println("Using fallback Razorpay key")
	}

	fmt.Printf("Order items returned: %+v\n", orderItems)
	fmt.Printf("Rendering template: razorpay.html\n")

	c.HTML(http.StatusOK, "razorpay.html", orderItems)
}

func (p *PaymentHandler) VerifyPayment(c *gin.Context) {
	fmt.Println("=== VerifyPayment Handler Called ===")

	razorpayPaymentID := c.PostForm("razorpay_payment_id")
	razorpayOrderID := c.PostForm("razorpay_order_id")
	razorpaySignature := c.PostForm("razorpay_signature")
	orderID := c.PostForm("order_id")
	paymentID := c.PostForm("payment_id")

	fmt.Printf("Payment data received:\n")
	fmt.Printf("  razorpay_payment_id: '%s'\n", razorpayPaymentID)
	fmt.Printf("  razorpay_order_id: '%s'\n", razorpayOrderID)
	fmt.Printf("  razorpay_signature: '%s'\n", razorpaySignature)
	fmt.Printf("  order_id: '%s'\n", orderID)
	fmt.Printf("  payment_id: '%s'\n", paymentID)

	if razorpayPaymentID == "" || razorpaySignature == "" || razorpayOrderID == "" {
		errorRes := response.ClientResponse(http.StatusBadRequest, "Missing payment verification data", nil, "required fields are empty")
		c.JSON(http.StatusBadRequest, errorRes)
		return
	}

	// Signature verification using razorpay_order_id
	keySecret := "Fdn882N4S98gX13ndo2DRugY"
	data := razorpayOrderID + "|" + razorpayPaymentID
	fmt.Printf("Signature data: %s\n", data)
	h := hmac.New(sha256.New, []byte(keySecret))
	h.Write([]byte(data))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	if razorpaySignature != expectedSignature {
		fmt.Printf("Signature verification failed. Expected: %s, Received: %s\n", expectedSignature, razorpaySignature)
		errorRes := response.ClientResponse(http.StatusBadRequest, "Invalid payment signature", nil, "signature mismatch")
		c.JSON(http.StatusBadRequest, errorRes)
		return
	}

	// Pass order_id (application's internal order ID) to the use case
	err := p.usecase.VerifyPayment(razorpayPaymentID, razorpaySignature, orderID)
	if err != nil {
		fmt.Printf("Verification error: %v\n", err)
		errorRes := response.ClientResponse(http.StatusInternalServerError, "could not update payment details", nil, err.Error())
		c.JSON(http.StatusInternalServerError, errorRes)
		return
	}

	successRes := response.ClientResponse(http.StatusOK, "Successfully updated payment details", nil, nil)
	c.JSON(http.StatusOK, successRes)
}