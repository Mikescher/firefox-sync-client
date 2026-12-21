package termext

const (
	colorReset = "\033[0m"
	colorRed   = "\033[31m"
	colorGray  = "\033[37m"
)

func Red(v string) string {
	return colorRed + v + colorReset
}

func Gray(v string) string {
	return colorGray + v + colorReset
}
