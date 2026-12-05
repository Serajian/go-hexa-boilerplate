package metrics

import "github.com/prometheus/client_golang/prometheus"

type AuthMetrics struct {
	userInvitationsTotal   *prometheus.CounterVec
	userRegistrationsTotal prometheus.Counter
	otpSentTotal           prometheus.Counter
	otpVerifySuccessTotal  prometheus.Counter
	otpVerifyFailureTotal  prometheus.Counter
}

func newAuthMetrics() (AuthMetrics, []prometheus.Collector) {
	userInvitationsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_user_invitations_total",
			Help: "Total number of successful user invitations.",
		},
		[]string{"target"},
	)

	userRegistrationsTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_user_registrations_total",
		Help: "Total number of successful user registrations.",
	})

	otpSentTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_otp_sent_total",
		Help: "Total number of OTPs sent.",
	})

	otpVerifySuccessTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_otp_verify_success_total",
		Help: "Total number of successful OTP verifications.",
	})

	otpVerifyFailureTotal := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "app_otp_verify_failure_total",
		Help: "Total number of failed OTP verifications.",
	})

	metrics := AuthMetrics{
		userInvitationsTotal:   userInvitationsTotal,
		userRegistrationsTotal: userRegistrationsTotal,
		otpSentTotal:           otpSentTotal,
		otpVerifySuccessTotal:  otpVerifySuccessTotal,
		otpVerifyFailureTotal:  otpVerifyFailureTotal,
	}

	collectors := []prometheus.Collector{
		userInvitationsTotal,
		userRegistrationsTotal,
		otpSentTotal,
		otpVerifySuccessTotal,
		otpVerifyFailureTotal,
	}

	return metrics, collectors
}

func (m *AuthMetrics) IncUserInvitationsTotal(target string) {
	m.userInvitationsTotal.WithLabelValues(target).Inc()
}

func (m *AuthMetrics) IncUserRegistrationsTotal() {
	m.userRegistrationsTotal.Inc()
}

func (m *AuthMetrics) IncOTPSentTotal() {
	m.otpSentTotal.Inc()
}

func (m *AuthMetrics) IncOTPVerifySuccessTotal() {
	m.otpVerifySuccessTotal.Inc()
}

func (m *AuthMetrics) IncOTPVerifyFailureTotal() {
	m.otpVerifyFailureTotal.Inc()
}
