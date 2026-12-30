package controller

type Server struct {
	src     string
	service string
}

func NewServer(src string) (Server, error) {
	var new Server
	new.src = src

	//check if compose file exists
	composeErr := CheckIfComposeExists(src)
	if composeErr != nil {
		return Server{}, composeErr
	}
	service, err := ReadServiceName(src)
	if err != nil {
		return Server{}, err
	}
	new.service = service
	return new, nil
}

//server methods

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

//reading methods

func (s Server) GetPlayerCount() (int, int, error) {
	return ReadUserCount(s)
}
