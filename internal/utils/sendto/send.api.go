package sendto

type MailRequest struct {
	ToEmail     string `json:"toEmail"`
	MessageBody string `json:"messagBody"`
	Subject     string `json:"subject"`
	Attachment  string `json:"attachment"`
}
