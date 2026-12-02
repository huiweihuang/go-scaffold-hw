package bizerrors

type IBizError interface {
	Code() int
	InnerError() error
	error
}
