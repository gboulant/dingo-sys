package stdout

type StdoutHandler struct {
	reader  *StdoutReader
	process func(line string)
	running bool
}

func NewStdoutHandler(process func(line string)) (*StdoutHandler, error) {
	reader, err := NewStdoutReader()
	if err != nil {
		return nil, err
	}
	reader.Deactivate() // Not automatically activated, only at Start
	return &StdoutHandler{reader: reader, process: process, running: false}, nil
}

func (h *StdoutHandler) Start() {
	h.running = true
	go func() {
		for h.running {
			line, _ := h.reader.ReadString('\n')
			h.process(line)
		}
	}()
	h.reader.Activate()
}

func (h *StdoutHandler) Stop() {
	h.running = false
	h.reader.Deactivate()
}
