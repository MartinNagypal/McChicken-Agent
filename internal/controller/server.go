package controller

type Server struct {
	src     string
	service string
}

func NewServer(src string) Server {
	var new Server
	new.src = src
	service, _ := ReadServiceName(src)
	new.service = service
	return new
}

func (s Server) Start() (string, error) {
	return execute(s.src, "up", "-d")
}

func (s Server) Stop() (string, error) {
	return execute(s.src, "down")
}

func (s Server) Restart() (string, error) {
	return execute(s.src, "restart")
}

func (s Server) GetServiceName() string {
	return s.service
}
