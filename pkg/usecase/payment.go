package usecase

import (
	interfaces "CrocsClub/pkg/repository/interfaces"
	services "CrocsClub/pkg/usecase/interfaces"
	"CrocsClub/pkg/utils/models"
	"fmt"
	"strconv"
	"github.com/razorpay/razorpay-go"
)

type paymentUsecase struct {
	repository interfaces.PaymentRepository
}

func NewPaymentUseCase(repo interfaces.PaymentRepository) services.PaymentUseCase {
	return &paymentUsecase{
		repository: repo,
	}
}

func (p *paymentUsecase) MakePaymentRazorPay(orderID string, userID int) (models.OrderPaymentDetails, error) {
	var orderDetails models.OrderPaymentDetails

	// Convert orderID
	newid, err := strconv.Atoi(orderID)
	if err != nil || newid <= 0 {
		return models.OrderPaymentDetails{}, fmt.Errorf("invalid orderID: %v", orderID)
	}
	orderDetails.OrderID = newid
	orderDetails.UserID = userID

	// Get username
	username, err := p.repository.FindUsername(userID)
	if err != nil {
		return models.OrderPaymentDetails{}, err
	}
	orderDetails.Username = username

	// Get final price
	newfinal, err := p.repository.FindPrice(newid)
	if err != nil {
		return models.OrderPaymentDetails{}, err
	}
	orderDetails.FinalPrice = newfinal

	// Razorpay client
	client := razorpay.NewClient("rzp_test_R9XISvBDIptPnR", "Fdn882N4S98gX13ndo2DRugY")
	data := map[string]interface{}{
		"amount":   int(orderDetails.FinalPrice) * 1000, // paise
		"currency": "INR",
		"receipt":  fmt.Sprintf("order_%d", newid),
	}

	body, err := client.Order.Create(data, nil)
	if err != nil {
		return models.OrderPaymentDetails{}, err
	}

	razorPayOrderID := body["id"].(string)
	// orderDetails.Razor_id = razorPayOrderID
	orderDetails. RazorID = razorPayOrderID

	return orderDetails, nil
}

// Razorpay client initialization
// client := razorpay.NewClient(os.Getenv("RAZORPAY_KEY_ID"), os.Getenv("RAZORPAY_KEY_SECRET"))

// // Order creation with proper amount calculation
// data := map[string]interface{}{
//     "amount":   int(orderDetails.FinalPrice * 100), // Correct paise conversion (×100, not ×1000)
//     "currency": "INR",
//     "receipt":  fmt.Sprintf("order_%d", newid),
// }

// body, err := client.Order.Create(data, nil)
// if err != nil {
//     return models.OrderPaymentDetails{}, fmt.Errorf("failed to create razorpay order: %w", err)
// }

// // Safely extract razorpay order ID
// razorPayOrderID, ok := body["id"].(string)
// if !ok {
//     return models.OrderPaymentDetails{}, fmt.Errorf("invalid razorpay order ID format")
// }

// orderDetails.RazorID = razorPayOrderID
// return orderDetails, nil


func (p *paymentUsecase) VerifyPayment(paymentID string, razorID string, orderID string) error {
	fmt.Println("paymetn Id", paymentID, " razorId ", razorID, " orderId ", orderID)

	err := p.repository.UpdatePaymentDetails(orderID, paymentID, razorID)
	if err != nil {
		return err
	}

	return nil

}

