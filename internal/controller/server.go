package controller

type server struct {
	src string
}

func NewServer(src string) server {
	return server{src: src}
}

func (s server) Start() (string, error) {
	return execute(s.src, "up", "-d")
}

func (s server) Stop() (string, error) {
	return execute(s.src, "down")
}

func (s server) Restart() (string, error) {
	return execute(s.src, "restart")
}
