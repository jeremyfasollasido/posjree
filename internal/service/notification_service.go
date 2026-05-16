package service

import "log"

type NotificationService struct {
	twilioAccountSID string
	twilioAuthToken  string
	twilioFromNumber string
	mailgunAPIKey    string
	mailgunDomain    string
}

func NewNotificationService(twilioAccountSID, twilioAuthToken, twilioFromNumber, mailgunAPIKey, mailgunDomain string) *NotificationService {
	return &NotificationService{
		twilioAccountSID: twilioAccountSID,
		twilioAuthToken:  twilioAuthToken,
		twilioFromNumber: twilioFromNumber,
		mailgunAPIKey:    mailgunAPIKey,
		mailgunDomain:    mailgunDomain,
	}
}

func (s *NotificationService) notifyOTP(email string, phone string, otpCode string) {
	s.SendOTPEmail(email, otpCode)
	s.SendOTPPhone(phone, otpCode)
}

func (s *NotificationService) SendOTPEmail(email string, otp string) {
	// Simulate sending email by logging the OTP
	log.Printf("Sending OTP %s to email: %s\n", otp, email)
}

func (s *NotificationService) SendOTPPhone(phone string, otp string) {
	// Simulate sending SMS by logging the OTP
	log.Printf("Sending OTP %s to phone: %s\n", otp, phone)
}
